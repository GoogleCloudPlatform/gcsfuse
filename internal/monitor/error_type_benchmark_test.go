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
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"syscall"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/jacobsa/timeutil"
	"google.golang.org/api/googleapi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var benchErrorTypeSink metrics.ErrorType

func BenchmarkGCSErrorType(b *testing.B) {
	cases := []struct {
		name string
		err  error
	}{
		{name: "nil", err: nil},
		{name: "not_found", err: &gcs.NotFoundError{Err: errors.New("missing")}},
		{name: "http_429", err: &googleapi.Error{Code: http.StatusTooManyRequests}},
		{name: "grpc_unavailable", err: status.Error(codes.Unavailable, "down")},
		{name: "wrapped_grpc", err: fmt.Errorf("op: %w", status.Error(codes.ResourceExhausted, "quota"))},
		{name: "connection_error", err: syscall.ECONNRESET},
		{name: "checksum_mismatch", err: status.Error(codes.InvalidArgument, "Object crc32c mismatch")},
		{name: "unknown", err: errors.New("other")},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchErrorTypeSink = gcsErrorType(tc.err)
			}
		})
	}
}

func BenchmarkMonitoringBucketStatObject(b *testing.B) {
	ctx := context.Background()
	otelHandle, err := metrics.NewOTelMetrics(ctx, 1, 100)
	if err != nil {
		b.Fatal(err)
	}
	handles := []struct {
		name string
		mh   metrics.MetricHandle
	}{
		{name: "noop", mh: metrics.NewNoopMetrics()},
		{name: "otel", mh: otelHandle},
	}

	for _, h := range handles {
		rawBucket := fake.NewFakeBucket(timeutil.RealClock(), "bench-bucket", gcs.BucketType{})
		if _, err := rawBucket.CreateObject(ctx, &gcs.CreateObjectRequest{
			Name:     "existing.txt",
			Contents: io.NopCloser(strings.NewReader("")),
		}); err != nil {
			b.Fatal(err)
		}
		mb := NewMonitoringBucket(rawBucket, h.mh)

		b.Run("handle="+h.name+"/outcome=ok", func(b *testing.B) {
			b.ReportAllocs()
			req := &gcs.StatObjectRequest{Name: "existing.txt"}
			for b.Loop() {
				_, _, _ = mb.StatObject(ctx, req)
			}
		})
		b.Run("handle="+h.name+"/outcome=not_found", func(b *testing.B) {
			b.ReportAllocs()
			req := &gcs.StatObjectRequest{Name: "missing.txt"}
			for b.Loop() {
				_, _, _ = mb.StatObject(ctx, req)
			}
		})
	}
}
