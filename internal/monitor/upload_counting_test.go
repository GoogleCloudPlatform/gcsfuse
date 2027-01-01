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
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type uploadBytesRecorder struct {
	metrics.MetricHandle
	total atomic.Int64
}

func (r *uploadBytesRecorder) GcsUploadBytesCount(inc int64) {
	r.total.Add(inc)
}

type failingReader struct {
	data []byte
	err  error
	read bool
}

func (r *failingReader) Read(p []byte) (int, error) {
	if r.read {
		return 0, r.err
	}
	r.read = true
	n := copy(p, r.data)
	return n, r.err
}

type spyWriterToReader struct {
	data          []byte
	err           error
	readCalled    bool
	writeToCalled bool
}

func (r *spyWriterToReader) Read(p []byte) (int, error) {
	r.readCalled = true
	return 0, io.EOF
}

func (r *spyWriterToReader) WriteTo(w io.Writer) (int64, error) {
	r.writeToCalled = true
	if len(r.data) == 0 {
		return 0, r.err
	}
	n, err := w.Write(r.data)
	if err != nil {
		return int64(n), err
	}
	return int64(n), r.err
}

type stubWriter struct {
	buf       bytes.Buffer
	failAfter int
	err       error
}

func (w *stubWriter) Write(p []byte) (int, error) {
	if w.err != nil && w.failAfter >= 0 && len(p) > w.failAfter {
		n, _ := w.buf.Write(p[:w.failAfter])
		return n, w.err
	}
	return w.buf.Write(p)
}

func (w *stubWriter) Close() error          { return nil }
func (w *stubWriter) Flush() (int64, error) { return int64(w.buf.Len()), nil }
func (w *stubWriter) ObjectName() string    { return "obj" }
func (w *stubWriter) Attrs() *storage.ObjectAttrs {
	return &storage.ObjectAttrs{Name: "obj", Size: int64(w.buf.Len())}
}
func (w *stubWriter) Abort() error { return nil }

type stubUploadBucket struct {
	gcs.Bucket
	writer         *stubWriter
	seenContents   io.Reader
	seenFinalizeW  gcs.Writer
	seenFlushW     gcs.Writer
	seenAbortW     gcs.Writer
	createWriterEr error
}

func (b *stubUploadBucket) CreateObject(_ context.Context, req *gcs.CreateObjectRequest) (*gcs.Object, error) {
	b.seenContents = req.Contents
	if req.Contents != nil {
		// Copy into a plain writer (no io.ReaderFrom), matching bucketHandle.CreateObject.
		if _, err := io.Copy(discardGCSWriter{}, req.Contents); err != nil {
			return nil, err
		}
	}
	return &gcs.Object{Name: req.Name}, nil
}

func (b *stubUploadBucket) CreateObjectChunkWriter(_ context.Context, _ *gcs.CreateObjectRequest, _ func(int64)) (gcs.Writer, error) {
	if b.createWriterEr != nil {
		return nil, b.createWriterEr
	}
	return b.writer, nil
}

func (b *stubUploadBucket) CreateAppendableObjectWriter(_ context.Context, _ *gcs.CreateObjectChunkWriterRequest) (gcs.Writer, error) {
	if b.createWriterEr != nil {
		return nil, b.createWriterEr
	}
	return b.writer, nil
}

func (b *stubUploadBucket) FinalizeUpload(_ context.Context, w gcs.Writer) (*gcs.MinObject, error) {
	b.seenFinalizeW = w
	return &gcs.MinObject{Name: "obj"}, nil
}

func (b *stubUploadBucket) FlushPendingWrites(_ context.Context, w gcs.Writer) (*gcs.MinObject, error) {
	b.seenFlushW = w
	return &gcs.MinObject{Name: "obj"}, nil
}

func (b *stubUploadBucket) AbortUpload(_ context.Context, w gcs.Writer) error {
	b.seenAbortW = w
	return nil
}

func TestUploadCounting_CreateObject(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("counts uploaded bytes and does not mutate caller request", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		raw := fake.NewFakeBucket(timeutil.RealClock(), "b", gcs.BucketType{})
		mb := NewMonitoringBucket(raw, rec)

		origReader := strings.NewReader("hello upload world")
		req := &gcs.CreateObjectRequest{Name: "obj.txt", Contents: origReader}
		_, err := mb.CreateObject(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, int64(len("hello upload world")), rec.total.Load())
		// Retry safety: req.Contents must not have been overwritten with a wrapper.
		assert.Equal(t, origReader, req.Contents)
	})

	t.Run("nil contents is safe", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		mb := NewMonitoringBucket(&stubUploadBucket{}, rec)

		_, err := mb.CreateObject(ctx, &gcs.CreateObjectRequest{Name: "empty.txt", Contents: nil})
		require.NoError(t, err)
		assert.Zero(t, rec.total.Load())
	})

	t.Run("partial failed read counts only bytes actually read", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		stub := &stubUploadBucket{}
		mb := NewMonitoringBucket(stub, rec)

		req := &gcs.CreateObjectRequest{
			Name:     "partial.txt",
			Contents: &failingReader{data: []byte("abcde"), err: errors.New("disk read failed")},
		}
		_, err := mb.CreateObject(ctx, req)
		require.Error(t, err)
		assert.Equal(t, int64(5), rec.total.Load())
		_, implementsWriterTo := stub.seenContents.(io.WriterTo)
		assert.False(t, implementsWriterTo)
	})

	t.Run("preserves io.WriterTo and counts bytes via WriteTo", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		stub := &stubUploadBucket{}
		mb := NewMonitoringBucket(stub, rec)

		spy := &spyWriterToReader{data: []byte("symlink-target")}
		req := &gcs.CreateObjectRequest{Name: "link", Contents: spy}
		_, err := mb.CreateObject(ctx, req)
		require.NoError(t, err)
		_, implementsWriterTo := stub.seenContents.(io.WriterTo)
		assert.True(t, implementsWriterTo)
		assert.True(t, spy.writeToCalled)
		assert.False(t, spy.readCalled)
		assert.Equal(t, int64(len("symlink-target")), rec.total.Load())
		assert.Same(t, spy, req.Contents)
	})

	t.Run("preserves io.WriterTo for empty strings.Reader", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		stub := &stubUploadBucket{}
		mb := NewMonitoringBucket(stub, rec)

		_, err := mb.CreateObject(ctx, &gcs.CreateObjectRequest{
			Name:     "dir/",
			Contents: strings.NewReader(""),
		})
		require.NoError(t, err)
		_, implementsWriterTo := stub.seenContents.(io.WriterTo)
		assert.True(t, implementsWriterTo)
		assert.Zero(t, rec.total.Load())
	})

	t.Run("partial failed WriteTo counts bytes written", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		stub := &stubUploadBucket{}
		mb := NewMonitoringBucket(stub, rec)

		spy := &spyWriterToReader{data: []byte("abc"), err: errors.New("write failed")}
		_, err := mb.CreateObject(ctx, &gcs.CreateObjectRequest{Name: "partial-wt", Contents: spy})
		require.Error(t, err)
		assert.True(t, spy.writeToCalled)
		assert.False(t, spy.readCalled)
		assert.Equal(t, int64(3), rec.total.Load())
	})
}

func TestUploadCounting_EmptyStringsReaderNoCopyAlloc(t *testing.T) {
	wrapped := newUploadSourceReader(strings.NewReader(""), metrics.NewNoopMetrics())
	var dst io.Writer = discardGCSWriter{}

	allocs := testing.AllocsPerRun(100, func() {
		if _, err := io.Copy(dst, wrapped); err != nil {
			t.Fatalf("io.Copy failed: %v", err)
		}
	})
	assert.Zero(t, allocs)
}

func TestUploadCounting_WritersAndUnwrapping(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("chunk writer counts writes and unwraps on finalize, flush, abort", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		innerW := &stubWriter{failAfter: -1}
		stub := &stubUploadBucket{writer: innerW}
		mb := NewMonitoringBucket(stub, rec)

		w, err := mb.CreateObjectChunkWriter(ctx, &gcs.CreateObjectRequest{Name: "obj"}, nil)
		require.NoError(t, err)
		n, err := w.Write([]byte("hello "))
		require.NoError(t, err)
		assert.Equal(t, 6, n)
		n, err = w.Write([]byte("gcs"))
		require.NoError(t, err)
		assert.Equal(t, 3, n)
		assert.Equal(t, int64(9), rec.total.Load())

		_, err = mb.FlushPendingWrites(ctx, w)
		require.NoError(t, err)
		assert.Same(t, innerW, stub.seenFlushW)

		_, err = mb.FinalizeUpload(ctx, w)
		require.NoError(t, err)
		assert.Same(t, innerW, stub.seenFinalizeW)

		require.NoError(t, mb.AbortUpload(ctx, w))
		assert.Same(t, innerW, stub.seenAbortW)
	})

	t.Run("appendable writer and short failing write", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		innerW := &stubWriter{failAfter: 4, err: errors.New("stream broken")}
		stub := &stubUploadBucket{writer: innerW}
		mb := NewMonitoringBucket(stub, rec)

		w, err := mb.CreateAppendableObjectWriter(ctx, &gcs.CreateObjectChunkWriterRequest{
			CreateObjectRequest: gcs.CreateObjectRequest{Name: "append.txt"},
		})
		require.NoError(t, err)
		n, err := w.Write([]byte("123456789"))
		require.Error(t, err)
		assert.Equal(t, 4, n)
		assert.Equal(t, int64(4), rec.total.Load())
	})

	t.Run("error creating writer returns unwrapped error", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		wantErr := errors.New("dial error")
		stub := &stubUploadBucket{createWriterEr: wantErr}
		mb := NewMonitoringBucket(stub, rec)

		w, err := mb.CreateObjectChunkWriter(ctx, &gcs.CreateObjectRequest{Name: "obj"}, nil)
		assert.Nil(t, w)
		assert.ErrorIs(t, err, wantErr)
	})

	t.Run("fake bucket type assertion succeeds through monitoringBucket", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		raw := fake.NewFakeBucket(timeutil.RealClock(), "fake-bucket", gcs.BucketType{})
		mb := NewMonitoringBucket(raw, rec)

		w, err := mb.CreateObjectChunkWriter(ctx, &gcs.CreateObjectRequest{Name: "fake.txt"}, nil)
		require.NoError(t, err)
		_, err = w.Write([]byte("fake-payload"))
		require.NoError(t, err)
		obj, err := mb.FinalizeUpload(ctx, w)
		require.NoError(t, err)
		assert.Equal(t, uint64(len("fake-payload")), obj.Size)
		assert.Equal(t, int64(len("fake-payload")), rec.total.Load())
	})

	t.Run("zonal fake bucket appendable writer succeeds through monitoringBucket", func(t *testing.T) {
		t.Parallel()
		rec := &uploadBytesRecorder{MetricHandle: metrics.NewNoopMetrics()}
		raw := fake.NewFakeBucket(timeutil.RealClock(), "zonal-fake-bucket", gcs.BucketType{Zonal: true})
		mb := NewMonitoringBucket(raw, rec)

		w, err := mb.CreateAppendableObjectWriter(ctx, &gcs.CreateObjectChunkWriterRequest{
			CreateObjectRequest: gcs.CreateObjectRequest{Name: "zonal-fake.txt"},
		})
		require.NoError(t, err)
		_, err = w.Write([]byte("zonal-payload"))
		require.NoError(t, err)
		obj, err := mb.FlushPendingWrites(ctx, w)
		require.NoError(t, err)
		assert.Equal(t, uint64(len("zonal-payload")), obj.Size)
		assert.Equal(t, int64(len("zonal-payload")), rec.total.Load())
	})
}
