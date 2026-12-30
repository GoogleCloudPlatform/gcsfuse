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
	"io"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
)

type discardGCSWriter struct{}

func (discardGCSWriter) Write(p []byte) (int, error) { return len(p), nil }
func (discardGCSWriter) Close() error                { return nil }
func (discardGCSWriter) Flush() (int64, error)       { return 0, nil }
func (discardGCSWriter) ObjectName() string          { return "bench" }
func (discardGCSWriter) Attrs() *storage.ObjectAttrs { return nil }
func (discardGCSWriter) Abort() error                { return nil }

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) { return len(p), nil }

func BenchmarkUploadCounting_Writer(b *testing.B) {
	ctx := context.Background()
	otelHandle, err := metrics.NewOTelMetrics(ctx, 1, 100)
	if err != nil {
		b.Fatal(err)
	}
	sizes := []struct {
		name string
		size int
	}{
		{name: "32KiB", size: 32 << 10},
		{name: "1MiB", size: 1 << 20},
	}

	for _, sz := range sizes {
		buf := make([]byte, sz.size)
		b.Run("size="+sz.name+"/handle=none", func(b *testing.B) {
			var w gcs.Writer = discardGCSWriter{}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = w.Write(buf)
			}
		})
		b.Run("size="+sz.name+"/handle=noop", func(b *testing.B) {
			var w gcs.Writer = countingWriter{Writer: discardGCSWriter{}, mh: metrics.NewNoopMetrics()}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = w.Write(buf)
			}
		})
		b.Run("size="+sz.name+"/handle=otel", func(b *testing.B) {
			var w gcs.Writer = countingWriter{Writer: discardGCSWriter{}, mh: otelHandle}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = w.Write(buf)
			}
		})
	}
}

func BenchmarkUploadCounting_WriterParallel(b *testing.B) {
	ctx := context.Background()
	otelHandle, err := metrics.NewOTelMetrics(ctx, 1, 100)
	if err != nil {
		b.Fatal(err)
	}
	cases := []struct {
		name   string
		writer gcs.Writer
	}{
		{name: "none", writer: discardGCSWriter{}},
		{name: "noop", writer: countingWriter{Writer: discardGCSWriter{}, mh: metrics.NewNoopMetrics()}},
		{name: "otel", writer: countingWriter{Writer: discardGCSWriter{}, mh: otelHandle}},
	}
	buf := make([]byte, 32<<10)
	for _, tc := range cases {
		b.Run("size=32KiB/handle="+tc.name, func(b *testing.B) {
			w := tc.writer
			b.ReportAllocs()
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					_, _ = w.Write(buf)
				}
			})
		})
	}
}

func BenchmarkUploadCounting_Reader(b *testing.B) {
	ctx := context.Background()
	otelHandle, err := metrics.NewOTelMetrics(ctx, 1, 100)
	if err != nil {
		b.Fatal(err)
	}
	sizes := []struct {
		name string
		size int
	}{
		{name: "32KiB", size: 32 << 10},
		{name: "1MiB", size: 1 << 20},
	}

	for _, sz := range sizes {
		buf := make([]byte, sz.size)
		b.Run("size="+sz.name+"/handle=none", func(b *testing.B) {
			var r io.Reader = zeroReader{}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = r.Read(buf)
			}
		})
		b.Run("size="+sz.name+"/handle=noop", func(b *testing.B) {
			var r io.Reader = uploadSourceReader{Reader: zeroReader{}, mh: metrics.NewNoopMetrics()}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = r.Read(buf)
			}
		})
		b.Run("size="+sz.name+"/handle=otel", func(b *testing.B) {
			var r io.Reader = uploadSourceReader{Reader: zeroReader{}, mh: otelHandle}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = r.Read(buf)
			}
		})
	}
}
