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
	"sync"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/gcswait"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/fuse/fuseutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type clientLatencyEvent struct {
	latency time.Duration
	op      metrics.FsOp
}

type latencyRecorder struct {
	metrics.MetricHandle
	total  []clientLatencyEvent
	client []clientLatencyEvent
}

func (r *latencyRecorder) FsOpsLatency(_ context.Context, latency time.Duration, fsOp metrics.FsOp) {
	r.total = append(r.total, clientLatencyEvent{latency: latency, op: fsOp})
}

func (r *latencyRecorder) FsOpsClientLatencies(_ context.Context, latency time.Duration, fsOp metrics.FsOp) {
	r.client = append(r.client, clientLatencyEvent{latency: latency, op: fsOp})
}

type waitSimFS struct {
	fuseutil.NotImplementedFileSystem
	clientWork time.Duration
	gcsWait    time.Duration
	fanOut     bool
}

func (f *waitSimFS) LookUpInode(ctx context.Context, _ *fuseops.LookUpInodeOp) error {
	if f.clientWork > 0 {
		time.Sleep(f.clientWork)
	}
	if f.gcsWait <= 0 {
		return nil
	}
	if !f.fanOut {
		w := gcswait.Start(ctx)
		time.Sleep(f.gcsWait)
		w.End()
		return nil
	}
	// Two parallel GCS calls whose goroutines use Detach, while the op waits once.
	w := gcswait.Start(ctx)
	gctx := gcswait.Detach(ctx)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gw := gcswait.Start(gctx)
			time.Sleep(f.gcsWait)
			gw.End()
		}()
	}
	wg.Wait()
	w.End()
	return nil
}

func TestMonitoring_ClientLatencies(t *testing.T) {
	t.Parallel()

	t.Run("no GCS wait records full latency", func(t *testing.T) {
		t.Parallel()
		rec := &latencyRecorder{MetricHandle: metrics.NewNoopMetrics()}
		fs := WithMonitoring(&waitSimFS{clientWork: 15 * time.Millisecond}, rec)

		require.NoError(t, fs.LookUpInode(context.Background(), &fuseops.LookUpInodeOp{}))
		require.Len(t, rec.total, 1)
		require.Len(t, rec.client, 1)
		assert.Equal(t, metrics.FsOpLookUpInodeAttr, rec.client[0].op)
		assert.Equal(t, rec.total[0].latency, rec.client[0].latency)
	})

	t.Run("blocked GCS wait is subtracted", func(t *testing.T) {
		t.Parallel()
		rec := &latencyRecorder{MetricHandle: metrics.NewNoopMetrics()}
		fs := WithMonitoring(&waitSimFS{
			clientWork: 10 * time.Millisecond,
			gcsWait:    30 * time.Millisecond,
		}, rec)

		require.NoError(t, fs.LookUpInode(context.Background(), &fuseops.LookUpInodeOp{}))
		require.Len(t, rec.total, 1)
		require.Len(t, rec.client, 1)
		assert.GreaterOrEqual(t, rec.total[0].latency, 40*time.Millisecond)
		assert.GreaterOrEqual(t, rec.client[0].latency, 8*time.Millisecond)
		assert.Less(t, rec.client[0].latency, 25*time.Millisecond)
	})

	t.Run("parallel fan-out with Detach counts wait once", func(t *testing.T) {
		t.Parallel()
		rec := &latencyRecorder{MetricHandle: metrics.NewNoopMetrics()}
		fs := WithMonitoring(&waitSimFS{
			clientWork: 15 * time.Millisecond,
			gcsWait:    25 * time.Millisecond,
			fanOut:     true,
		}, rec)

		require.NoError(t, fs.LookUpInode(context.Background(), &fuseops.LookUpInodeOp{}))
		require.Len(t, rec.total, 1)
		require.Len(t, rec.client, 1)
		assert.GreaterOrEqual(t, rec.client[0].latency, 10*time.Millisecond)
		assert.Less(t, rec.client[0].latency, rec.total[0].latency)
	})
}
