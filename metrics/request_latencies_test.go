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

package metrics

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
)

func TestGcsRequestLatencies_Sub100msBucketBoundaries(t *testing.T) {
	ctx := context.Background()
	m, rd := setupOTel(ctx, t)

	latencies := []time.Duration{
		1 * time.Millisecond,   // bucket 0: <= 1ms
		2 * time.Millisecond,   // bucket 1: (1ms, 2ms]
		4 * time.Millisecond,   // bucket 2: (2ms, 4ms]
		7 * time.Millisecond,   // bucket 3: (4ms, 10ms]
		15 * time.Millisecond,  // bucket 4: (10ms, 20ms]
		33 * time.Millisecond,  // bucket 5: (20ms, 50ms]
		75 * time.Millisecond,  // bucket 6: (50ms, 100ms]
		150 * time.Millisecond, // bucket 7: (100ms, 200ms]
	}
	var expectedSum int64
	for _, d := range latencies {
		m.GcsRequestLatencies(ctx, d, "MultiRangeDownloader::Add")
		expectedSum += d.Milliseconds()
	}
	waitForMetricsProcessing()

	attrs := attribute.NewSet(attribute.String("gcs_method", "MultiRangeDownloader::Add"))
	expectedBuckets := map[int]uint64{
		0: 1,
		1: 1,
		2: 1,
		3: 1,
		4: 1,
		5: 1,
		6: 1,
		7: 1,
	}
	VerifyHistogramFull[int64](t, ctx, rd, "gcs/request_latencies", attrs, uint64(len(latencies)), expectedSum, expectedBuckets)

	// Re-collect to assert the exact explicit bucket boundary list.
	allMetrics := gatherHistogramMetrics(ctx, t, rd)
	metricMap, ok := allMetrics["gcs/request_latencies"]
	require.True(t, ok, "gcs/request_latencies metric not found")
	dp, ok := metricMap[attrs.Encoded(attribute.DefaultEncoder())]
	require.True(t, ok, "DataPoint not found for MultiRangeDownloader::Add")
	assert.Equal(t, []float64{
		1, 2, 4, 10, 20, 50,
		100, 200, 400, 800, 1500, 3000, 5000, 10000, 20000, 50000, 100000, 200000, 500000,
	}, dp.Bounds)
}
