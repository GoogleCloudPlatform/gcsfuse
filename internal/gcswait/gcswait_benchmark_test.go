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

package gcswait_test

import (
	"context"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/gcswait"
)

var (
	benchDurationSink time.Duration
	benchCtxSink      context.Context
	benchOpSink       *gcswait.Op
)

func BenchmarkNewAndBlocked(b *testing.B) {
	base := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		start := time.Now()
		ctx, op := gcswait.New(base, start)
		benchCtxSink = ctx
		benchOpSink = op
		benchDurationSink = op.Blocked(start)
	}
}

func BenchmarkStartEnd_WithOp(b *testing.B) {
	ctx, _ := gcswait.New(context.Background(), time.Now())
	b.ReportAllocs()
	for b.Loop() {
		w := gcswait.Start(ctx)
		w.End()
	}
}

func BenchmarkStartEnd_NoOp(b *testing.B) {
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		w := gcswait.Start(ctx)
		w.End()
	}
}

func BenchmarkDetach(b *testing.B) {
	ctx, _ := gcswait.New(context.Background(), time.Now())
	b.ReportAllocs()
	for b.Loop() {
		benchCtxSink = gcswait.Detach(ctx)
	}
}
