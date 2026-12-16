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
	"sync"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/gcswait"
	"github.com/stretchr/testify/assert"
)

func TestOp_SequentialWaitsAddUp(t *testing.T) {
	t.Parallel()
	start := time.Now()
	ctx, op := gcswait.New(context.Background(), start)

	w1 := gcswait.Start(ctx)
	time.Sleep(15 * time.Millisecond)
	w1.End()

	time.Sleep(10 * time.Millisecond)

	w2 := gcswait.Start(ctx)
	time.Sleep(15 * time.Millisecond)
	w2.End()

	end := time.Now()
	blocked := op.Blocked(end)
	elapsed := end.Sub(start)
	assert.GreaterOrEqual(t, blocked, 25*time.Millisecond)
	assert.LessOrEqual(t, blocked, elapsed)
	assert.GreaterOrEqual(t, elapsed-blocked, 5*time.Millisecond)
}

func TestOp_DetachHidesTimer(t *testing.T) {
	t.Parallel()
	start := time.Now()
	ctx, op := gcswait.New(context.Background(), start)
	detached := gcswait.Detach(ctx)

	w := gcswait.Start(detached)
	time.Sleep(10 * time.Millisecond)
	w.End()

	assert.Zero(t, op.Blocked(time.Now()))
}

func TestOp_NoTimerAndNilSafe(t *testing.T) {
	t.Parallel()

	// Context without Op.
	w := gcswait.Start(context.Background())
	w.End()

	// Nil context and nil Op.
	var nilCtx context.Context
	wNil := gcswait.Start(nilCtx)
	wNil.End()
	assert.Nil(t, gcswait.Detach(nilCtx))

	var nilOp *gcswait.Op
	assert.Zero(t, nilOp.Blocked(time.Now()))
}

func TestOp_ClampedToElapsed(t *testing.T) {
	t.Parallel()
	start := time.Now()
	ctx, op := gcswait.New(context.Background(), start)

	w := gcswait.Start(ctx)
	time.Sleep(20 * time.Millisecond)
	w.End()

	// Querying Blocked with an end timestamp earlier than the accumulated wait
	// must clamp to the elapsed duration (and never return negative).
	assert.Equal(t, 5*time.Millisecond, op.Blocked(start.Add(5*time.Millisecond)))
	assert.Zero(t, op.Blocked(start.Add(-5*time.Millisecond)))
}

func TestOp_ConcurrentEnd(t *testing.T) {
	t.Parallel()
	start := time.Now()
	ctx, op := gcswait.New(context.Background(), start)

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := gcswait.Start(ctx)
			time.Sleep(2 * time.Millisecond)
			w.End()
		}()
	}
	wg.Wait()

	end := time.Now()
	assert.Positive(t, op.Blocked(end))
	assert.LessOrEqual(t, op.Blocked(end), end.Sub(start))
}
