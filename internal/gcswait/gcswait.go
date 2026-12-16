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

package gcswait

import (
	"context"
	"sync/atomic"
	"time"
)

type key struct{}

// Op adds up the time one FUSE operation waits on GCS.
type Op struct {
	start   time.Time
	blocked atomic.Int64 // ns
}

// New attaches an Op to the operation's context. Called once per op, in invokeWrapped.
func New(ctx context.Context, start time.Time) (context.Context, *Op) {
	op := &Op{start: start}
	return context.WithValue(ctx, key{}, op), op
}

// Wait is returned by Start; call End when the blocking call returns.
type Wait struct {
	op    *Op
	start time.Time
}

// Start is called before the operation blocks on GCS (a no-op for background work).
func Start(ctx context.Context) Wait {
	if ctx == nil {
		return Wait{}
	}
	op, _ := ctx.Value(key{}).(*Op)
	if op == nil {
		return Wait{}
	}
	return Wait{op: op, start: time.Now()}
}

// End is called when the blocking call returns.
func (w Wait) End() {
	if w.op != nil {
		w.op.blocked.Add(int64(time.Since(w.start)))
	}
}

// Detach returns ctx without the Op. Goroutines that the operation starts to call
// GCS in parallel use it, and the operation times its own wait for them instead.
func Detach(ctx context.Context) context.Context {
	if ctx == nil {
		return nil
	}
	return context.WithValue(ctx, key{}, (*Op)(nil))
}

// Blocked returns the time blocked on GCS, clamped to [0, end.Sub(op.start)].
func (op *Op) Blocked(end time.Time) time.Duration {
	if op == nil {
		return 0
	}
	elapsed := max(int64(end.Sub(op.start)), 0)
	blocked := max(op.blocked.Load(), 0)
	return time.Duration(min(blocked, elapsed))
}
