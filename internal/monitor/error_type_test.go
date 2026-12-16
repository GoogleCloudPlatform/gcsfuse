// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package monitor

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"

	"cloud.google.com/go/auth"
	"cloud.google.com/go/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type timeoutNetError struct {
	timeout bool
}

func (e timeoutNetError) Error() string   { return "net error" }
func (e timeoutNetError) Timeout() bool   { return e.timeout }
func (e timeoutNetError) Temporary() bool { return false }

type customGRPCStatusError struct {
	st *status.Status
}

func (e customGRPCStatusError) Error() string {
	return "custom grpc error"
}

func (e customGRPCStatusError) GRPCStatus() *status.Status {
	return e.st
}

func TestGCSErrorType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want metrics.ErrorType
	}{
		{name: "nil", err: nil, want: metrics.ErrorTypeOKAttr},
		{name: "gcs NotFoundError", err: &gcs.NotFoundError{Err: errors.New("missing")}, want: metrics.ErrorTypeNOTFOUNDAttr},
		{name: "storage ErrObjectNotExist", err: storage.ErrObjectNotExist, want: metrics.ErrorTypeNOTFOUNDAttr},
		{name: "storage ErrBucketNotExist", err: storage.ErrBucketNotExist, want: metrics.ErrorTypeNOTFOUNDAttr},
		{name: "wrapped storage ErrObjectNotExist", err: fmt.Errorf("wrap: %w", storage.ErrObjectNotExist), want: metrics.ErrorTypeNOTFOUNDAttr},
		{name: "gcs PreconditionError", err: &gcs.PreconditionError{Err: errors.New("stale")}, want: metrics.ErrorTypeFAILEDPRECONDITIONAttr},
		{name: "context Canceled", err: context.Canceled, want: metrics.ErrorTypeCANCELLEDAttr},
		{name: "wrapped context Canceled", err: fmt.Errorf("read: %w", context.Canceled), want: metrics.ErrorTypeCANCELLEDAttr},
		{name: "context DeadlineExceeded", err: context.DeadlineExceeded, want: metrics.ErrorTypeTIMEOUTAttr},
		{name: "HTTP 400", err: &googleapi.Error{Code: http.StatusBadRequest}, want: metrics.ErrorTypeINVALIDARGUMENTAttr},
		{name: "HTTP 400 checksum mismatch", err: &googleapi.Error{Code: http.StatusBadRequest, Message: "Provided CRC32C doesn't match calculated CRC32C"}, want: metrics.ErrorTypeCHECKSUMMISMATCHAttr},
		{name: "HTTP 401", err: &googleapi.Error{Code: http.StatusUnauthorized}, want: metrics.ErrorTypeUNAUTHENTICATEDAttr},
		{name: "HTTP 403", err: &googleapi.Error{Code: http.StatusForbidden}, want: metrics.ErrorTypePERMISSIONDENIEDAttr},
		{name: "HTTP 404", err: &googleapi.Error{Code: http.StatusNotFound}, want: metrics.ErrorTypeNOTFOUNDAttr},
		{name: "HTTP 408", err: &googleapi.Error{Code: http.StatusRequestTimeout}, want: metrics.ErrorTypeDEADLINEEXCEEDEDAttr},
		{name: "HTTP 504", err: &googleapi.Error{Code: http.StatusGatewayTimeout}, want: metrics.ErrorTypeDEADLINEEXCEEDEDAttr},
		{name: "HTTP 409", err: &googleapi.Error{Code: http.StatusConflict}, want: metrics.ErrorTypeABORTEDAttr},
		{name: "HTTP 412", err: &googleapi.Error{Code: http.StatusPreconditionFailed}, want: metrics.ErrorTypeFAILEDPRECONDITIONAttr},
		{name: "HTTP 416", err: &googleapi.Error{Code: http.StatusRequestedRangeNotSatisfiable}, want: metrics.ErrorTypeOUTOFRANGEAttr},
		{name: "HTTP 429", err: &googleapi.Error{Code: http.StatusTooManyRequests}, want: metrics.ErrorTypeRESOURCEEXHAUSTEDAttr},
		{name: "HTTP 499", err: &googleapi.Error{Code: 499}, want: metrics.ErrorTypeCANCELLEDAttr},
		{name: "HTTP 501", err: &googleapi.Error{Code: http.StatusNotImplemented}, want: metrics.ErrorTypeUNIMPLEMENTEDAttr},
		{name: "HTTP 502", err: &googleapi.Error{Code: http.StatusBadGateway}, want: metrics.ErrorTypeUNAVAILABLEAttr},
		{name: "HTTP 503", err: &googleapi.Error{Code: http.StatusServiceUnavailable}, want: metrics.ErrorTypeUNAVAILABLEAttr},
		{name: "HTTP 500", err: &googleapi.Error{Code: http.StatusInternalServerError}, want: metrics.ErrorTypeINTERNALAttr},
		{name: "HTTP 599", err: &googleapi.Error{Code: 599}, want: metrics.ErrorTypeINTERNALAttr},
		{name: "HTTP 418 unknown", err: &googleapi.Error{Code: http.StatusTeapot}, want: metrics.ErrorTypeUNKNOWNAttr},
		{name: "auth Error", err: &auth.Error{Err: errors.New("bad creds")}, want: metrics.ErrorTypeAUTHENTICATIONERRORAttr},
		{name: "oauth2 RetrieveError", err: &oauth2.RetrieveError{ErrorCode: "invalid_grant"}, want: metrics.ErrorTypeAUTHENTICATIONERRORAttr},
		{name: "gRPC Canceled", err: status.Error(codes.Canceled, "c"), want: metrics.ErrorTypeCANCELLEDAttr},
		{name: "gRPC Unknown", err: status.Error(codes.Unknown, "u"), want: metrics.ErrorTypeUNKNOWNAttr},
		{name: "gRPC InvalidArgument", err: status.Error(codes.InvalidArgument, "ia"), want: metrics.ErrorTypeINVALIDARGUMENTAttr},
		{name: "gRPC InvalidArgument checksum mismatch", err: status.Error(codes.InvalidArgument, "Object crc32c mismatch"), want: metrics.ErrorTypeCHECKSUMMISMATCHAttr},
		{name: "gRPC DataLoss checksum mismatch", err: status.Error(codes.DataLoss, "Uploaded MD5 doesn't match"), want: metrics.ErrorTypeCHECKSUMMISMATCHAttr},
		{name: "gRPC DeadlineExceeded", err: status.Error(codes.DeadlineExceeded, "de"), want: metrics.ErrorTypeDEADLINEEXCEEDEDAttr},
		{name: "gRPC NotFound", err: status.Error(codes.NotFound, "nf"), want: metrics.ErrorTypeNOTFOUNDAttr},
		{name: "gRPC AlreadyExists", err: status.Error(codes.AlreadyExists, "ae"), want: metrics.ErrorTypeALREADYEXISTSAttr},
		{name: "gRPC PermissionDenied", err: status.Error(codes.PermissionDenied, "pd"), want: metrics.ErrorTypePERMISSIONDENIEDAttr},
		{name: "gRPC ResourceExhausted", err: status.Error(codes.ResourceExhausted, "re"), want: metrics.ErrorTypeRESOURCEEXHAUSTEDAttr},
		{name: "gRPC FailedPrecondition", err: status.Error(codes.FailedPrecondition, "fp"), want: metrics.ErrorTypeFAILEDPRECONDITIONAttr},
		{name: "gRPC Aborted", err: status.Error(codes.Aborted, "ab"), want: metrics.ErrorTypeABORTEDAttr},
		{name: "gRPC OutOfRange", err: status.Error(codes.OutOfRange, "oor"), want: metrics.ErrorTypeOUTOFRANGEAttr},
		{name: "gRPC Unimplemented", err: status.Error(codes.Unimplemented, "ui"), want: metrics.ErrorTypeUNIMPLEMENTEDAttr},
		{name: "gRPC Internal", err: status.Error(codes.Internal, "in"), want: metrics.ErrorTypeINTERNALAttr},
		{name: "gRPC Unavailable", err: status.Error(codes.Unavailable, "un"), want: metrics.ErrorTypeUNAVAILABLEAttr},
		{name: "gRPC DataLoss", err: status.Error(codes.DataLoss, "dl"), want: metrics.ErrorTypeDATALOSSAttr},
		{name: "gRPC Unauthenticated", err: status.Error(codes.Unauthenticated, "ua"), want: metrics.ErrorTypeUNAUTHENTICATEDAttr},
		{name: "wrapped gRPC Unavailable", err: fmt.Errorf("rpc: %w", status.Error(codes.Unavailable, "down")), want: metrics.ErrorTypeUNAVAILABLEAttr},
		{name: "gRPC Unavailable connection refused message", err: status.Error(codes.Unavailable, "dial tcp 10.0.0.1:443: connection refused"), want: metrics.ErrorTypeCONNECTIONERRORAttr},
		{name: "gRPC Unavailable DNS message", err: status.Error(codes.Unavailable, "dns: no such host"), want: metrics.ErrorTypeDNSFAILUREAttr},
		{name: "gRPC Unavailable TLS message", err: status.Error(codes.Unavailable, "x509: certificate signed by unknown authority"), want: metrics.ErrorTypeTLSFAILUREAttr},
		{name: "gRPC out of range code", err: status.Error(codes.Code(999), "weird"), want: metrics.ErrorTypeUNKNOWNAttr},
		{name: "gRPC nil status", err: customGRPCStatusError{st: nil}, want: metrics.ErrorTypeUNKNOWNAttr},
		{name: "gRPC OK status on non-nil error", err: customGRPCStatusError{st: status.New(codes.OK, "ok")}, want: metrics.ErrorTypeUNKNOWNAttr},
		{name: "net timeout error", err: timeoutNetError{timeout: true}, want: metrics.ErrorTypeTIMEOUTAttr},
		{name: "net non-timeout error", err: timeoutNetError{timeout: false}, want: metrics.ErrorTypeUNKNOWNAttr},
		{name: "DNS error", err: &net.DNSError{Err: "no such host", Name: "storage.googleapis.com"}, want: metrics.ErrorTypeDNSFAILUREAttr},
		{name: "TLS UnknownAuthorityError", err: x509.UnknownAuthorityError{}, want: metrics.ErrorTypeTLSFAILUREAttr},
		{name: "TLS RecordHeaderError", err: tls.RecordHeaderError{Msg: "bad record"}, want: metrics.ErrorTypeTLSFAILUREAttr},
		{name: "TLS CertificateVerificationError wrapped in OpError", err: &net.OpError{Op: "dial", Net: "tcp", Err: &tls.CertificateVerificationError{Err: errors.New("bad cert")}}, want: metrics.ErrorTypeTLSFAILUREAttr},
		{name: "net OpError", err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("broken")}, want: metrics.ErrorTypeCONNECTIONERRORAttr},
		{name: "ECONNREFUSED", err: syscall.ECONNREFUSED, want: metrics.ErrorTypeCONNECTIONERRORAttr},
		{name: "ECONNRESET", err: syscall.ECONNRESET, want: metrics.ErrorTypeCONNECTIONERRORAttr},
		{name: "EPIPE", err: syscall.EPIPE, want: metrics.ErrorTypeCONNECTIONERRORAttr},
		{name: "ErrUnexpectedEOF", err: io.ErrUnexpectedEOF, want: metrics.ErrorTypeCONNECTIONERRORAttr},
		{name: "auth message error", err: errors.New("failed to refresh oauth token"), want: metrics.ErrorTypeAUTHENTICATIONERRORAttr},
		{name: "generic error", err: errors.New("boom"), want: metrics.ErrorTypeUNKNOWNAttr},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, gcsErrorType(tc.err))
		})
	}
}

type requestCountEvent struct {
	inc    int64
	errTyp metrics.ErrorType
	method metrics.GcsMethod
}

type requestCountRecorder struct {
	metrics.MetricHandle
	events []requestCountEvent
}

func (r *requestCountRecorder) GcsRequestCount(inc int64, errorType metrics.ErrorType, gcsMethod metrics.GcsMethod) {
	r.events = append(r.events, requestCountEvent{inc: inc, errTyp: errorType, method: gcsMethod})
}

func TestCaptureMultiRangeDownloaderMetrics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want metrics.ErrorType
	}{
		{name: "nil", err: nil, want: metrics.ErrorTypeOKAttr},
		{name: "io.EOF", err: io.EOF, want: metrics.ErrorTypeOKAttr},
		{name: "wrapped io.EOF", err: fmt.Errorf("mrd: %w", io.EOF), want: metrics.ErrorTypeOKAttr},
		{name: "context canceled", err: context.Canceled, want: metrics.ErrorTypeCANCELLEDAttr},
		{name: "gRPC unavailable", err: status.Error(codes.Unavailable, "retry"), want: metrics.ErrorTypeUNAVAILABLEAttr},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := &requestCountRecorder{MetricHandle: metrics.NewNoopMetrics()}
			CaptureMultiRangeDownloaderMetrics(context.Background(), rec, metrics.GcsMethodMultiRangeDownloaderAddAttr, time.Now(), tc.err)
			require.Len(t, rec.events, 1)
			assert.Equal(t, requestCountEvent{
				inc:    1,
				errTyp: tc.want,
				method: metrics.GcsMethodMultiRangeDownloaderAddAttr,
			}, rec.events[0])
		})
	}
}

func TestMonitoringBucket_RecordsErrorTypeThroughOTel(t *testing.T) {
	ctx := context.Background()
	origProvider := otel.GetMeterProvider()
	t.Cleanup(func() { otel.SetMeterProvider(origProvider) })

	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	otel.SetMeterProvider(provider)

	mh, err := metrics.NewOTelMetrics(ctx, 1, 100)
	require.NoError(t, err)

	rawBucket := fake.NewFakeBucket(timeutil.RealClock(), "test-bucket", gcs.BucketType{})
	_, err = rawBucket.CreateObject(ctx, &gcs.CreateObjectRequest{
		Name:     "existing.txt",
		Contents: io.NopCloser(strings.NewReader("")),
	})
	require.NoError(t, err)

	mb := NewMonitoringBucket(rawBucket, mh)

	_, _, err = mb.StatObject(ctx, &gcs.StatObjectRequest{Name: "existing.txt"})
	require.NoError(t, err)

	_, _, err = mb.StatObject(ctx, &gcs.StatObjectRequest{Name: "missing.txt"})
	var nf *gcs.NotFoundError
	require.ErrorAs(t, err, &nf)

	// Give async OTel goroutines a moment to drain.
	time.Sleep(50 * time.Millisecond)

	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(
			attribute.String("gcs_method", string(metrics.GcsMethodStatObjectAttr)),
			attribute.String("error_type", string(metrics.ErrorTypeOKAttr)),
		), 1)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(
			attribute.String("gcs_method", string(metrics.GcsMethodStatObjectAttr)),
			attribute.String("error_type", string(metrics.ErrorTypeNOTFOUNDAttr)),
		), 1)
}
