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
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"

	"cloud.google.com/go/auth"
	"cloud.google.com/go/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// gcsErrorType maps a GCS request error to a bounded error_type value aligned
// with the GCS Go SDK v1.71.0 error.type classifier. nil maps to OK.
func gcsErrorType(err error) metrics.ErrorType {
	if err == nil {
		return metrics.ErrorTypeOKAttr
	}
	var nf *gcs.NotFoundError
	if errors.As(err, &nf) || errors.Is(err, storage.ErrObjectNotExist) || errors.Is(err, storage.ErrBucketNotExist) {
		return metrics.ErrorTypeNOTFOUNDAttr
	}
	var pe *gcs.PreconditionError
	if errors.As(err, &pe) {
		return metrics.ErrorTypeFAILEDPRECONDITIONAttr
	}
	switch {
	case errors.Is(err, context.Canceled):
		return metrics.ErrorTypeCANCELLEDAttr
	case errors.Is(err, context.DeadlineExceeded):
		return metrics.ErrorTypeTIMEOUTAttr
	}
	var gErr *googleapi.Error
	if errors.As(err, &gErr) {
		if gErr.Code == http.StatusBadRequest && isChecksumMessage(strings.ToLower(gErr.Message)) {
			return metrics.ErrorTypeCHECKSUMMISMATCHAttr
		}
		return fromHTTPStatus(gErr.Code)
	}
	var authErr *auth.Error
	var oauthErr *oauth2.RetrieveError
	if errors.As(err, &authErr) || errors.As(err, &oauthErr) {
		return metrics.ErrorTypeAUTHENTICATIONERRORAttr
	}
	// gRPC: look for the status interface directly instead of status.FromError,
	// which formats err.Error() for every non-gRPC error. Unknown and Unavailable
	// can wrap client-side or network failures, so check transport errors first.
	var grpcType metrics.ErrorType
	var hasGRPC bool
	var grpcErr interface{ GRPCStatus() *status.Status }
	if errors.As(err, &grpcErr) {
		if s := grpcErr.GRPCStatus(); s != nil && s.Code() != codes.OK {
			if (s.Code() == codes.InvalidArgument || s.Code() == codes.DataLoss) && isChecksumMessage(strings.ToLower(s.Message())) {
				return metrics.ErrorTypeCHECKSUMMISMATCHAttr
			}
			grpcType = fromGRPCCode(s.Code())
			if s.Code() != codes.Unknown && s.Code() != codes.Unavailable {
				return grpcType
			}
			hasGRPC = true
		}
	}
	if errType, ok := classifyTransportError(err); ok {
		return errType
	}
	if errType, ok := classifyErrorMessage(strings.ToLower(err.Error())); ok {
		return errType
	}
	if hasGRPC {
		return grpcType
	}
	return metrics.ErrorTypeUNKNOWNAttr
}

func classifyTransportError(err error) (metrics.ErrorType, bool) {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return metrics.ErrorTypeTIMEOUTAttr, true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return metrics.ErrorTypeDNSFAILUREAttr, true
	}
	var certInvalid x509.CertificateInvalidError
	var unknownAuth x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	var sysRoots x509.SystemRootsError
	var tlsRecord tls.RecordHeaderError
	var tlsVerify *tls.CertificateVerificationError
	if errors.As(err, &certInvalid) || errors.As(err, &unknownAuth) ||
		errors.As(err, &hostErr) || errors.As(err, &sysRoots) ||
		errors.As(err, &tlsRecord) || errors.As(err, &tlsVerify) {
		return metrics.ErrorTypeTLSFAILUREAttr, true
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) ||
		errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.EPIPE) || errors.Is(err, io.ErrUnexpectedEOF) {
		return metrics.ErrorTypeCONNECTIONERRORAttr, true
	}
	return "", false
}

func classifyErrorMessage(errStr string) (metrics.ErrorType, bool) {
	switch {
	case strings.Contains(errStr, "context canceled"):
		return metrics.ErrorTypeCANCELLEDAttr, true
	case strings.Contains(errStr, "context deadline exceeded") || strings.Contains(errStr, "timeout"):
		return metrics.ErrorTypeTIMEOUTAttr, true
	case isChecksumMessage(errStr) || strings.Contains(errStr, "checksum"):
		return metrics.ErrorTypeCHECKSUMMISMATCHAttr, true
	case strings.Contains(errStr, "tls") || strings.Contains(errStr, "certificate") || strings.Contains(errStr, "x509"):
		return metrics.ErrorTypeTLSFAILUREAttr, true
	case strings.Contains(errStr, "no such host") || strings.Contains(errStr, "no address"):
		return metrics.ErrorTypeDNSFAILUREAttr, true
	case strings.Contains(errStr, "connection refused") || strings.Contains(errStr, "connection reset") ||
		strings.Contains(errStr, "dial tcp") || strings.Contains(errStr, "broken pipe") || strings.Contains(errStr, "eof"):
		return metrics.ErrorTypeCONNECTIONERRORAttr, true
	case strings.Contains(errStr, "auth") || strings.Contains(errStr, "credentials") || strings.Contains(errStr, "token"):
		return metrics.ErrorTypeAUTHENTICATIONERRORAttr, true
	}
	return "", false
}

func isChecksumMessage(errStr string) bool {
	return (strings.Contains(errStr, "crc32c") || strings.Contains(errStr, "md5")) && strings.Contains(errStr, "match")
}

func fromHTTPStatus(code int) metrics.ErrorType {
	switch code {
	case http.StatusBadRequest:
		return metrics.ErrorTypeINVALIDARGUMENTAttr
	case http.StatusUnauthorized:
		return metrics.ErrorTypeUNAUTHENTICATEDAttr
	case http.StatusForbidden:
		return metrics.ErrorTypePERMISSIONDENIEDAttr
	case http.StatusNotFound:
		return metrics.ErrorTypeNOTFOUNDAttr
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return metrics.ErrorTypeDEADLINEEXCEEDEDAttr
	case http.StatusConflict:
		return metrics.ErrorTypeABORTEDAttr
	case http.StatusPreconditionFailed:
		return metrics.ErrorTypeFAILEDPRECONDITIONAttr
	case http.StatusRequestedRangeNotSatisfiable:
		return metrics.ErrorTypeOUTOFRANGEAttr
	case http.StatusTooManyRequests:
		return metrics.ErrorTypeRESOURCEEXHAUSTEDAttr
	case 499:
		return metrics.ErrorTypeCANCELLEDAttr
	case http.StatusNotImplemented:
		return metrics.ErrorTypeUNIMPLEMENTEDAttr
	case http.StatusBadGateway, http.StatusServiceUnavailable:
		return metrics.ErrorTypeUNAVAILABLEAttr
	}
	if code >= 500 {
		return metrics.ErrorTypeINTERNALAttr
	}
	return metrics.ErrorTypeUNKNOWNAttr
}

var grpcCodeToErrorType = [...]metrics.ErrorType{
	codes.OK:                 metrics.ErrorTypeOKAttr,
	codes.Canceled:           metrics.ErrorTypeCANCELLEDAttr,
	codes.Unknown:            metrics.ErrorTypeUNKNOWNAttr,
	codes.InvalidArgument:    metrics.ErrorTypeINVALIDARGUMENTAttr,
	codes.DeadlineExceeded:   metrics.ErrorTypeDEADLINEEXCEEDEDAttr,
	codes.NotFound:           metrics.ErrorTypeNOTFOUNDAttr,
	codes.AlreadyExists:      metrics.ErrorTypeALREADYEXISTSAttr,
	codes.PermissionDenied:   metrics.ErrorTypePERMISSIONDENIEDAttr,
	codes.ResourceExhausted:  metrics.ErrorTypeRESOURCEEXHAUSTEDAttr,
	codes.FailedPrecondition: metrics.ErrorTypeFAILEDPRECONDITIONAttr,
	codes.Aborted:            metrics.ErrorTypeABORTEDAttr,
	codes.OutOfRange:         metrics.ErrorTypeOUTOFRANGEAttr,
	codes.Unimplemented:      metrics.ErrorTypeUNIMPLEMENTEDAttr,
	codes.Internal:           metrics.ErrorTypeINTERNALAttr,
	codes.Unavailable:        metrics.ErrorTypeUNAVAILABLEAttr,
	codes.DataLoss:           metrics.ErrorTypeDATALOSSAttr,
	codes.Unauthenticated:    metrics.ErrorTypeUNAUTHENTICATEDAttr,
}

func fromGRPCCode(c codes.Code) metrics.ErrorType {
	if int(c) < len(grpcCodeToErrorType) {
		return grpcCodeToErrorType[c]
	}
	return metrics.ErrorTypeUNKNOWNAttr
}
