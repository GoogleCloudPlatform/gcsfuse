// Copyright 2024 Google LLC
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

// For now, we are not writing the unit test, which requires multiple
// version of same object. As this is not supported by fake-storage-server.
// Although API is exposed to enable the object versioning for a bucket,
// but it returns "method not allowed" when we call it.

package fake

import (
	"bytes"
	"errors"
	"io"

	"cloud.google.com/go/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
)

// errWriterAborted is returned by Write and Close after Abort.
var errWriterAborted = errors.New("writer aborted")

// FakeObjectWriter is a mock implementation of storage.Writer used by FakeBucket.
// TODO(b/584925513): Fail Write and Close once the context the writer was
// created with is canceled, like the real writer.
type FakeObjectWriter struct {
	io.WriteCloser
	buf bytes.Buffer
	storage.ObjectAttrs
	bkt     *bucket
	req     *gcs.CreateObjectRequest
	Object  *gcs.MinObject // Object created by writer
	append  bool
	aborted bool
}

func (w *FakeObjectWriter) Write(p []byte) (n int, err error) {
	if w.aborted {
		return 0, errWriterAborted
	}
	contents := w.buf.Bytes()
	// Validate for preconditions.
	if err := preconditionChecks(w.bkt, w.req, contents); err != nil {
		return 0, err
	}
	return w.buf.Write(p)
}

func (w *FakeObjectWriter) Close() error {
	if w.aborted {
		return errWriterAborted
	}
	contents := w.buf.Bytes()

	// Validate for preconditions.
	if err := preconditionChecks(w.bkt, w.req, contents); err != nil {
		return err
	}

	o, err := createOrUpdateFakeObject(w.bkt, w.req, contents, w.append)
	if err == nil {
		w.Object = storageutil.ConvertObjToMinObject(o)
	}

	return err
}

func (w *FakeObjectWriter) Flush() (int64, error) {
	err := w.Close()
	if err != nil {
		return 0, err
	}
	// After Flush creates/updates the object in the fake bucket, update the
	// writer's precondition to the flushed generation so subsequent writes and
	// Close on this open stream succeed (while still failing if the object is
	// deleted or overwritten externally).
	if w.Object != nil {
		reqCopy := *w.req
		gen := w.Object.Generation
		reqCopy.GenerationPrecondition = &gen
		reqCopy.MetaGenerationPrecondition = nil
		w.req = &reqCopy
	}
	return int64(w.buf.Len()), nil
}

func (w *FakeObjectWriter) ObjectName() string {
	return w.Name
}
func (w *FakeObjectWriter) Attrs() *storage.ObjectAttrs {
	return &w.ObjectAttrs
}

// Abort discards the upload: the object isn't created, and later writes and
// close fail.
func (w *FakeObjectWriter) Abort() error {
	w.aborted = true
	return nil
}

func NewFakeObjectWriter(b *bucket, req *gcs.CreateObjectRequest, append bool) (w gcs.Writer, err error) {
	// Check that the name is legal.
	err = checkName(req.Name)
	if err != nil {
		return
	}

	wr := &FakeObjectWriter{
		buf: bytes.Buffer{},
		bkt: b,
		req: req,
		ObjectAttrs: storage.ObjectAttrs{
			Name: req.Name,
		},
		append: append,
	}
	wr.ContentType = req.ContentType

	return wr, nil
}
