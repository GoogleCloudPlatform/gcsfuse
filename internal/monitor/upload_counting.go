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
	"io"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
)

// uploadSourceReader wraps the outbound CreateObjectRequest.Contents reader
// (e.g. a staged temp file or compose tail) and counts bytes as CreateObject
// copies them into its internal SDK writer (local source -> Read -> SDK -> GCS).
type uploadSourceReader struct {
	io.Reader
	mh metrics.MetricHandle
}

func (r uploadSourceReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if n > 0 {
		r.mh.GcsUploadBytesCount(int64(n))
	}
	return n, err
}

// uploadSourceWriterTo preserves io.WriterTo when the wrapped source implements
// it (e.g. strings.Reader for empty files, explicit dirs, and symlinks), so
// io.Copy can skip allocating its 32 KiB scratch buffer.
type uploadSourceWriterTo struct {
	uploadSourceReader
	wt io.WriterTo
}

func (r uploadSourceWriterTo) WriteTo(w io.Writer) (int64, error) {
	n, err := r.wt.WriteTo(w)
	if n > 0 {
		r.mh.GcsUploadBytesCount(n)
	}
	return n, err
}

// newUploadSourceReader wraps r to count uploaded bytes, preserving io.WriterTo
// only when r implements it.
func newUploadSourceReader(r io.Reader, mh metrics.MetricHandle) io.Reader {
	base := uploadSourceReader{Reader: r, mh: mh}
	if wt, ok := r.(io.WriterTo); ok {
		return uploadSourceWriterTo{uploadSourceReader: base, wt: wt}
	}
	return base
}

// countingWriter counts the bytes handed to the SDK writer for upload.
type countingWriter struct {
	gcs.Writer
	mh metrics.MetricHandle
}

func (w countingWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if n > 0 {
		w.mh.GcsUploadBytesCount(int64(n))
	}
	return n, err
}

// unwrapCountingWriter returns the writer the wrapped bucket created, so its
// own type checks still work.
func unwrapCountingWriter(w gcs.Writer) gcs.Writer {
	if cw, ok := w.(countingWriter); ok {
		return cw.Writer
	}
	return w
}
