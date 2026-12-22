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

package wrappers

import (
	"context"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/fuse/fuseutil"
)

type noopFS struct {
	fuseutil.NotImplementedFileSystem
}

func (*noopFS) LookUpInode(context.Context, *fuseops.LookUpInodeOp) error {
	return nil
}

func BenchmarkMonitoringInvokeWrapped(b *testing.B) {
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

	op := &fuseops.LookUpInodeOp{}
	for _, h := range handles {
		b.Run("handle="+h.name, func(b *testing.B) {
			fs := WithMonitoring(&noopFS{}, h.mh)
			b.ReportAllocs()
			for b.Loop() {
				_ = fs.LookUpInode(ctx, op)
			}
		})
	}
}
