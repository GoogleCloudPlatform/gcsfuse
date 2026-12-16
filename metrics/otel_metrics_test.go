// Copyright 2025 Google LLC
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

// **** DO NOT EDIT - FILE IS AUTO-GENERATED ****

package metrics

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

// metricValueMap maps attribute sets to metric values.
type metricValueMap map[string]int64

// metricHistogramMap maps attribute sets to histogram data points.
type metricHistogramMap map[string]metricdata.HistogramDataPoint[int64]

func waitForMetricsProcessing() {
	time.Sleep(5 * time.Millisecond)
}

func setupOTel(ctx context.Context, t *testing.T) (*otelMetrics, *metric.ManualReader) {
	t.Helper()
	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	otel.SetMeterProvider(provider)

	m, err := NewOTelMetrics(ctx, 10, 100)
	require.NoError(t, err)
	return m, reader
}

// gatherHistogramMetrics collects all histogram metrics from the reader.
// It returns a map where the key is the metric name, and the value is another map.
// The inner map's key is a string representation of the attributes,
// and the value is the metricdata.HistogramDataPoint.
func gatherHistogramMetrics(ctx context.Context, t *testing.T, rd *metric.ManualReader) map[string]map[string]metricdata.HistogramDataPoint[int64] {
	t.Helper()
	var rm metricdata.ResourceMetrics
	err := rd.Collect(ctx, &rm)
	require.NoError(t, err)

	results := make(map[string]map[string]metricdata.HistogramDataPoint[int64])
	encoder := attribute.DefaultEncoder() // Using default encoder

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			// We are interested in Histogram[int64].
			hist, ok := m.Data.(metricdata.Histogram[int64])
			if !ok {
				continue
			}

			metricMap := make(metricHistogramMap)
			for _, dp := range hist.DataPoints {
				if dp.Count == 0 {
					continue
				}

				metricMap[dp.Attributes.Encoded(encoder)] = dp
			}

			if len(metricMap) > 0 {
				results[m.Name] = metricMap
			}
		}
	}

	return results
}

// gatherNonZeroCounterMetrics collects all non-zero counter metrics from the reader.
// It returns a map where the key is the metric name, and the value is another map.
// The inner map's key is a string representation of the attributes,
// and the value is the metric's value.
func gatherNonZeroCounterMetrics(ctx context.Context, t *testing.T, rd *metric.ManualReader) map[string]map[string]int64 {
	t.Helper()
	var rm metricdata.ResourceMetrics
	err := rd.Collect(ctx, &rm)
	require.NoError(t, err)

	results := make(map[string]map[string]int64)
	encoder := attribute.DefaultEncoder()

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			// We are interested in Sum[int64] which corresponds to int_counter.
			sum, ok := m.Data.(metricdata.Sum[int64])
			if !ok {
				continue
			}

			metricMap := make(metricValueMap)
			for _, dp := range sum.DataPoints {
				if dp.Value == 0 {
					continue
				}

				metricMap[dp.Attributes.Encoded(encoder)] = dp.Value
			}

			if len(metricMap) > 0 {
				results[m.Name] = metricMap
			}
		}
	}

	return results
}

func TestBufferedReadFallbackTriggerCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "reason_insufficient_memory",
			f: func(m *otelMetrics) {
				m.BufferedReadFallbackTriggerCount(5, "insufficient_memory")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("reason", "insufficient_memory")): 5,
			},
		},
		{
			name: "reason_random_read_detected",
			f: func(m *otelMetrics) {
				m.BufferedReadFallbackTriggerCount(5, "random_read_detected")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("reason", "random_read_detected")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.BufferedReadFallbackTriggerCount(5, "insufficient_memory")
				m.BufferedReadFallbackTriggerCount(2, "random_read_detected")
				m.BufferedReadFallbackTriggerCount(3, "insufficient_memory")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("reason", "insufficient_memory")): 8,
				attribute.NewSet(attribute.String("reason", "random_read_detected")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.BufferedReadFallbackTriggerCount(-5, "insufficient_memory")
				m.BufferedReadFallbackTriggerCount(2, "insufficient_memory")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("reason", "insufficient_memory")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["buffered_read/fallback_trigger_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "buffered_read/fallback_trigger_count metric should not be found")
				return
			}
			require.True(t, ok, "buffered_read/fallback_trigger_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestBufferedReadReadLatency(t *testing.T) {
	ctx := context.Background()
	encoder := attribute.DefaultEncoder()
	m, rd := setupOTel(ctx, t)
	var totalLatency time.Duration
	latencies := []time.Duration{100 * time.Microsecond, 200 * time.Microsecond}

	for _, latency := range latencies {
		m.BufferedReadReadLatency(ctx, latency)
		totalLatency += latency
	}
	waitForMetricsProcessing()

	metrics := gatherHistogramMetrics(ctx, t, rd)
	metric, ok := metrics["buffered_read/read_latency"]
	require.True(t, ok, "buffered_read/read_latency metric not found")

	s := attribute.NewSet()
	expectedKey := s.Encoded(encoder)
	dp, ok := metric[expectedKey]
	require.True(t, ok, "DataPoint not found for key: %s", expectedKey)
	assert.Equal(t, uint64(len(latencies)), dp.Count)
	assert.Equal(t, totalLatency.Microseconds(), dp.Sum)
}

func TestFileCacheReadBytesCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "read_type_Parallel",
			f: func(m *otelMetrics) {
				m.FileCacheReadBytesCount(5, "Parallel")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Parallel")): 5,
			},
		},
		{
			name: "read_type_Random",
			f: func(m *otelMetrics) {
				m.FileCacheReadBytesCount(5, "Random")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Random")): 5,
			},
		},
		{
			name: "read_type_Sequential",
			f: func(m *otelMetrics) {
				m.FileCacheReadBytesCount(5, "Sequential")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Sequential")): 5,
			},
		},
		{
			name: "read_type_Unknown",
			f: func(m *otelMetrics) {
				m.FileCacheReadBytesCount(5, "Unknown")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Unknown")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.FileCacheReadBytesCount(5, "Parallel")
				m.FileCacheReadBytesCount(2, "Random")
				m.FileCacheReadBytesCount(3, "Parallel")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("read_type", "Parallel")): 8,
				attribute.NewSet(attribute.String("read_type", "Random")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.FileCacheReadBytesCount(-5, "Parallel")
				m.FileCacheReadBytesCount(2, "Parallel")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("read_type", "Parallel")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["file_cache/read_bytes_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "file_cache/read_bytes_count metric should not be found")
				return
			}
			require.True(t, ok, "file_cache/read_bytes_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestFileCacheReadCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "cache_hit_true_read_type_Parallel",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, true, "Parallel")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Parallel")): 5,
			},
		},
		{
			name: "cache_hit_true_read_type_Random",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, true, "Random")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Random")): 5,
			},
		},
		{
			name: "cache_hit_true_read_type_Sequential",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, true, "Sequential")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Sequential")): 5,
			},
		},
		{
			name: "cache_hit_true_read_type_Unknown",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, true, "Unknown")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Unknown")): 5,
			},
		},
		{
			name: "cache_hit_false_read_type_Parallel",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, false, "Parallel")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("read_type", "Parallel")): 5,
			},
		},
		{
			name: "cache_hit_false_read_type_Random",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, false, "Random")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("read_type", "Random")): 5,
			},
		},
		{
			name: "cache_hit_false_read_type_Sequential",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, false, "Sequential")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("read_type", "Sequential")): 5,
			},
		},
		{
			name: "cache_hit_false_read_type_Unknown",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, false, "Unknown")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("read_type", "Unknown")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(5, true, "Parallel")
				m.FileCacheReadCount(2, true, "Random")
				m.FileCacheReadCount(3, true, "Parallel")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Parallel")): 8,
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Random")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.FileCacheReadCount(-5, true, "Parallel")
				m.FileCacheReadCount(2, true, "Parallel")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Parallel")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["file_cache/read_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "file_cache/read_count metric should not be found")
				return
			}
			require.True(t, ok, "file_cache/read_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestFileCacheReadLatencies(t *testing.T) {
	tests := []struct {
		name      string
		latencies []time.Duration
		cacheHit  bool
	}{
		{
			name:      "cache_hit_true",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			cacheHit:  true,
		},
		{
			name:      "cache_hit_false",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			cacheHit:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)
			var totalLatency time.Duration

			for _, latency := range tc.latencies {
				m.FileCacheReadLatencies(ctx, latency, tc.cacheHit)
				totalLatency += latency
			}
			waitForMetricsProcessing()

			metrics := gatherHistogramMetrics(ctx, t, rd)
			metric, ok := metrics["file_cache/read_latencies"]
			require.True(t, ok, "file_cache/read_latencies metric not found")

			var attrs []attribute.KeyValue
			attrs = append(attrs, attribute.Bool("cache_hit", tc.cacheHit))
			s := attribute.NewSet(attrs...)
			expectedKey := s.Encoded(encoder)
			dp, ok := metric[expectedKey]
			require.True(t, ok, "DataPoint not found for key: %s", expectedKey)
			assert.Equal(t, uint64(len(tc.latencies)), dp.Count)
			assert.Equal(t, totalLatency.Microseconds(), dp.Sum)
		})
	}
}

func TestFsOpsCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_op", "WriteFile")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.FsOpsCount(5, "BatchForget")
				m.FsOpsCount(2, "CreateFile")
				m.FsOpsCount(3, "BatchForget")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("fs_op", "BatchForget")): 8,
				attribute.NewSet(attribute.String("fs_op", "CreateFile")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.FsOpsCount(-5, "BatchForget")
				m.FsOpsCount(2, "BatchForget")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("fs_op", "BatchForget")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["fs/ops_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "fs/ops_count metric should not be found")
				return
			}
			require.True(t, ok, "fs/ops_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestFsOpsErrorCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_DEVICE_ERROR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_DIR_NOT_EMPTY_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DIR_NOT_EMPTY", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_DIR_ERROR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_DIR_ERROR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_FILE_EXISTS_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "FILE_EXISTS", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_INTERRUPT_ERROR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INTERRUPT_ERROR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_ARGUMENT_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_ARGUMENT", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_INVALID_OPERATION_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "INVALID_OPERATION", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_IO_ERROR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "IO_ERROR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_MISC_ERROR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "MISC_ERROR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_NETWORK_ERROR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NETWORK_ERROR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_A_DIR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_A_DIR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_NOT_IMPLEMENTED_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NOT_IMPLEMENTED", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_NO_FILE_OR_DIR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "NO_FILE_OR_DIR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_PERM_ERROR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PERM_ERROR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_PROCESS_RESOURCE_MGMT_ERROR_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "PROCESS_RESOURCE_MGMT_ERROR", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "WriteFile")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_BatchForget",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "BatchForget")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "BatchForget")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_CreateFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "CreateFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "CreateFile")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_CreateLink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "CreateLink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "CreateLink")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_CreateSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "CreateSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "CreateSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_FlushFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "FlushFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "FlushFile")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_ForgetInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "ForgetInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ForgetInode")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_GetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "GetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "GetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_LookUpInode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "LookUpInode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "LookUpInode")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_MkDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "MkDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "MkDir")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_MkNode",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "MkNode")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "MkNode")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_OpenDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "OpenDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "OpenDir")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_OpenFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "OpenFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "OpenFile")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_Others",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "Others")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "Others")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_ReadDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "ReadDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReadDir")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_ReadDirPlus",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "ReadDirPlus")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReadDirPlus")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_ReadFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "ReadFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReadFile")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_ReadSymlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "ReadSymlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReadSymlink")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_ReleaseDirHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "ReleaseDirHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReleaseDirHandle")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_ReleaseFileHandle",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "ReleaseFileHandle")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReleaseFileHandle")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_Rename",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "Rename")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "Rename")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_RmDir",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "RmDir")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "RmDir")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_SetInodeAttributes",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "SetInodeAttributes")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "SetInodeAttributes")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_SyncFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "SyncFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "SyncFile")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_Unlink",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "Unlink")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "Unlink")): 5,
			},
		},
		{
			name: "fs_error_category_TOO_MANY_OPEN_FILES_fs_op_WriteFile",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "TOO_MANY_OPEN_FILES", "WriteFile")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "WriteFile")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(5, "DEVICE_ERROR", "BatchForget")
				m.FsOpsErrorCount(2, "DEVICE_ERROR", "CreateFile")
				m.FsOpsErrorCount(3, "DEVICE_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "BatchForget")): 8,
				attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "CreateFile")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.FsOpsErrorCount(-5, "DEVICE_ERROR", "BatchForget")
				m.FsOpsErrorCount(2, "DEVICE_ERROR", "BatchForget")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "BatchForget")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["fs/ops_error_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "fs/ops_error_count metric should not be found")
				return
			}
			require.True(t, ok, "fs/ops_error_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestFsOpsLatency(t *testing.T) {
	tests := []struct {
		name      string
		latencies []time.Duration
		fsOp      FsOp
	}{
		{
			name:      "fs_op_BatchForget",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "BatchForget",
		},
		{
			name:      "fs_op_CreateFile",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "CreateFile",
		},
		{
			name:      "fs_op_CreateLink",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "CreateLink",
		},
		{
			name:      "fs_op_CreateSymlink",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "CreateSymlink",
		},
		{
			name:      "fs_op_FlushFile",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "FlushFile",
		},
		{
			name:      "fs_op_ForgetInode",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "ForgetInode",
		},
		{
			name:      "fs_op_GetInodeAttributes",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "GetInodeAttributes",
		},
		{
			name:      "fs_op_LookUpInode",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "LookUpInode",
		},
		{
			name:      "fs_op_MkDir",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "MkDir",
		},
		{
			name:      "fs_op_MkNode",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "MkNode",
		},
		{
			name:      "fs_op_OpenDir",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "OpenDir",
		},
		{
			name:      "fs_op_OpenFile",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "OpenFile",
		},
		{
			name:      "fs_op_Others",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "Others",
		},
		{
			name:      "fs_op_ReadDir",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "ReadDir",
		},
		{
			name:      "fs_op_ReadDirPlus",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "ReadDirPlus",
		},
		{
			name:      "fs_op_ReadFile",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "ReadFile",
		},
		{
			name:      "fs_op_ReadSymlink",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "ReadSymlink",
		},
		{
			name:      "fs_op_ReleaseDirHandle",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "ReleaseDirHandle",
		},
		{
			name:      "fs_op_ReleaseFileHandle",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "ReleaseFileHandle",
		},
		{
			name:      "fs_op_Rename",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "Rename",
		},
		{
			name:      "fs_op_RmDir",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "RmDir",
		},
		{
			name:      "fs_op_SetInodeAttributes",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "SetInodeAttributes",
		},
		{
			name:      "fs_op_SyncFile",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "SyncFile",
		},
		{
			name:      "fs_op_Unlink",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "Unlink",
		},
		{
			name:      "fs_op_WriteFile",
			latencies: []time.Duration{100 * time.Microsecond, 200 * time.Microsecond},
			fsOp:      "WriteFile",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)
			var totalLatency time.Duration

			for _, latency := range tc.latencies {
				m.FsOpsLatency(ctx, latency, tc.fsOp)
				totalLatency += latency
			}
			waitForMetricsProcessing()

			metrics := gatherHistogramMetrics(ctx, t, rd)
			metric, ok := metrics["fs/ops_latency"]
			require.True(t, ok, "fs/ops_latency metric not found")

			var attrs []attribute.KeyValue
			if tc.fsOp != "" {
				attrs = append(attrs, attribute.String("fs_op", string(tc.fsOp)))
			}
			s := attribute.NewSet(attrs...)
			expectedKey := s.Encoded(encoder)
			dp, ok := metric[expectedKey]
			require.True(t, ok, "DataPoint not found for key: %s", expectedKey)
			assert.Equal(t, uint64(len(tc.latencies)), dp.Count)
			assert.Equal(t, totalLatency.Microseconds(), dp.Sum)
		})
	}
}

func TestFsReadBytesCount(t *testing.T) {
	ctx := context.Background()
	encoder := attribute.DefaultEncoder()
	m, rd := setupOTel(ctx, t)

	m.FsReadBytesCount(1024)
	m.FsReadBytesCount(2048)
	waitForMetricsProcessing()

	metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
	metric, ok := metrics["fs/read_bytes_count"]
	require.True(t, ok, "fs/read_bytes_count metric not found")
	s := attribute.NewSet()
	assert.Equal(t, map[string]int64{s.Encoded(encoder): 3072}, metric, "Positive increments should be summed.")

	// Test negative increment
	m.FsReadBytesCount(-100)
	waitForMetricsProcessing()

	metrics = gatherNonZeroCounterMetrics(ctx, t, rd)
	metric, ok = metrics["fs/read_bytes_count"]
	require.True(t, ok, "fs/read_bytes_count metric not found after negative increment")
	assert.Equal(t, map[string]int64{s.Encoded(encoder): 3072}, metric, "Negative increment should not change the metric value.")
}

func TestFsStreamingWriteFallbackCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "open_mode_other_write_fallback_reason_concurrency_limit_breached",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "other", "concurrency_limit_breached")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "concurrency_limit_breached")): 5,
			},
		},
		{
			name: "open_mode_other_write_fallback_reason_existing_file",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "other", "existing_file")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "existing_file")): 5,
			},
		},
		{
			name: "open_mode_other_write_fallback_reason_other",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "other", "other")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "other")): 5,
			},
		},
		{
			name: "open_mode_other_write_fallback_reason_out_of_order",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "other", "out_of_order")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "out_of_order")): 5,
			},
		},
		{
			name: "open_mode_read_write_write_fallback_reason_concurrency_limit_breached",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "read_write", "concurrency_limit_breached")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "read_write"), attribute.String("write_fallback_reason", "concurrency_limit_breached")): 5,
			},
		},
		{
			name: "open_mode_read_write_write_fallback_reason_existing_file",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "read_write", "existing_file")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "read_write"), attribute.String("write_fallback_reason", "existing_file")): 5,
			},
		},
		{
			name: "open_mode_read_write_write_fallback_reason_other",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "read_write", "other")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "read_write"), attribute.String("write_fallback_reason", "other")): 5,
			},
		},
		{
			name: "open_mode_read_write_write_fallback_reason_out_of_order",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "read_write", "out_of_order")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "read_write"), attribute.String("write_fallback_reason", "out_of_order")): 5,
			},
		},
		{
			name: "open_mode_read_write_append_write_fallback_reason_concurrency_limit_breached",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "read_write_append", "concurrency_limit_breached")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "read_write_append"), attribute.String("write_fallback_reason", "concurrency_limit_breached")): 5,
			},
		},
		{
			name: "open_mode_read_write_append_write_fallback_reason_existing_file",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "read_write_append", "existing_file")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "read_write_append"), attribute.String("write_fallback_reason", "existing_file")): 5,
			},
		},
		{
			name: "open_mode_read_write_append_write_fallback_reason_other",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "read_write_append", "other")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "read_write_append"), attribute.String("write_fallback_reason", "other")): 5,
			},
		},
		{
			name: "open_mode_read_write_append_write_fallback_reason_out_of_order",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "read_write_append", "out_of_order")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "read_write_append"), attribute.String("write_fallback_reason", "out_of_order")): 5,
			},
		},
		{
			name: "open_mode_write_only_write_fallback_reason_concurrency_limit_breached",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "write_only", "concurrency_limit_breached")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "write_only"), attribute.String("write_fallback_reason", "concurrency_limit_breached")): 5,
			},
		},
		{
			name: "open_mode_write_only_write_fallback_reason_existing_file",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "write_only", "existing_file")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "write_only"), attribute.String("write_fallback_reason", "existing_file")): 5,
			},
		},
		{
			name: "open_mode_write_only_write_fallback_reason_other",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "write_only", "other")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "write_only"), attribute.String("write_fallback_reason", "other")): 5,
			},
		},
		{
			name: "open_mode_write_only_write_fallback_reason_out_of_order",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "write_only", "out_of_order")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "write_only"), attribute.String("write_fallback_reason", "out_of_order")): 5,
			},
		},
		{
			name: "open_mode_write_only_append_write_fallback_reason_concurrency_limit_breached",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "write_only_append", "concurrency_limit_breached")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "write_only_append"), attribute.String("write_fallback_reason", "concurrency_limit_breached")): 5,
			},
		},
		{
			name: "open_mode_write_only_append_write_fallback_reason_existing_file",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "write_only_append", "existing_file")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "write_only_append"), attribute.String("write_fallback_reason", "existing_file")): 5,
			},
		},
		{
			name: "open_mode_write_only_append_write_fallback_reason_other",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "write_only_append", "other")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "write_only_append"), attribute.String("write_fallback_reason", "other")): 5,
			},
		},
		{
			name: "open_mode_write_only_append_write_fallback_reason_out_of_order",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "write_only_append", "out_of_order")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("open_mode", "write_only_append"), attribute.String("write_fallback_reason", "out_of_order")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(5, "other", "concurrency_limit_breached")
				m.FsStreamingWriteFallbackCount(2, "other", "existing_file")
				m.FsStreamingWriteFallbackCount(3, "other", "concurrency_limit_breached")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "concurrency_limit_breached")): 8,
				attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "existing_file")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.FsStreamingWriteFallbackCount(-5, "other", "concurrency_limit_breached")
				m.FsStreamingWriteFallbackCount(2, "other", "concurrency_limit_breached")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "concurrency_limit_breached")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["fs/streaming_write_fallback_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "fs/streaming_write_fallback_count metric should not be found")
				return
			}
			require.True(t, ok, "fs/streaming_write_fallback_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestGcsDownloadBytesCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "read_type_Buffered",
			f: func(m *otelMetrics) {
				m.GcsDownloadBytesCount(5, "Buffered")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Buffered")): 5,
			},
		},
		{
			name: "read_type_Parallel",
			f: func(m *otelMetrics) {
				m.GcsDownloadBytesCount(5, "Parallel")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Parallel")): 5,
			},
		},
		{
			name: "read_type_Random",
			f: func(m *otelMetrics) {
				m.GcsDownloadBytesCount(5, "Random")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Random")): 5,
			},
		},
		{
			name: "read_type_Sequential",
			f: func(m *otelMetrics) {
				m.GcsDownloadBytesCount(5, "Sequential")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Sequential")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.GcsDownloadBytesCount(5, "Buffered")
				m.GcsDownloadBytesCount(2, "Parallel")
				m.GcsDownloadBytesCount(3, "Buffered")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("read_type", "Buffered")): 8,
				attribute.NewSet(attribute.String("read_type", "Parallel")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.GcsDownloadBytesCount(-5, "Buffered")
				m.GcsDownloadBytesCount(2, "Buffered")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("read_type", "Buffered")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["gcs/download_bytes_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "gcs/download_bytes_count metric should not be found")
				return
			}
			require.True(t, ok, "gcs/download_bytes_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestGcsReadBytesCount(t *testing.T) {
	ctx := context.Background()
	encoder := attribute.DefaultEncoder()
	m, rd := setupOTel(ctx, t)

	m.GcsReadBytesCount(1024)
	m.GcsReadBytesCount(2048)
	waitForMetricsProcessing()

	metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
	metric, ok := metrics["gcs/read_bytes_count"]
	require.True(t, ok, "gcs/read_bytes_count metric not found")
	s := attribute.NewSet()
	assert.Equal(t, map[string]int64{s.Encoded(encoder): 3072}, metric, "Positive increments should be summed.")

	// Test negative increment
	m.GcsReadBytesCount(-100)
	waitForMetricsProcessing()

	metrics = gatherNonZeroCounterMetrics(ctx, t, rd)
	metric, ok = metrics["gcs/read_bytes_count"]
	require.True(t, ok, "gcs/read_bytes_count metric not found after negative increment")
	assert.Equal(t, map[string]int64{s.Encoded(encoder): 3072}, metric, "Negative increment should not change the metric value.")
}

func TestGcsReadCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "read_type_Parallel",
			f: func(m *otelMetrics) {
				m.GcsReadCount(5, "Parallel")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Parallel")): 5,
			},
		},
		{
			name: "read_type_Random",
			f: func(m *otelMetrics) {
				m.GcsReadCount(5, "Random")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Random")): 5,
			},
		},
		{
			name: "read_type_Sequential",
			f: func(m *otelMetrics) {
				m.GcsReadCount(5, "Sequential")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Sequential")): 5,
			},
		},
		{
			name: "read_type_Unknown",
			f: func(m *otelMetrics) {
				m.GcsReadCount(5, "Unknown")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("read_type", "Unknown")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.GcsReadCount(5, "Parallel")
				m.GcsReadCount(2, "Random")
				m.GcsReadCount(3, "Parallel")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("read_type", "Parallel")): 8,
				attribute.NewSet(attribute.String("read_type", "Random")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.GcsReadCount(-5, "Parallel")
				m.GcsReadCount(2, "Parallel")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("read_type", "Parallel")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["gcs/read_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "gcs/read_count metric should not be found")
				return
			}
			require.True(t, ok, "gcs/read_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestGcsReaderCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "io_method_closed",
			f: func(m *otelMetrics) {
				m.GcsReaderCount(5, "closed")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("io_method", "closed")): 5,
			},
		},
		{
			name: "io_method_opened",
			f: func(m *otelMetrics) {
				m.GcsReaderCount(5, "opened")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("io_method", "opened")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.GcsReaderCount(5, "closed")
				m.GcsReaderCount(2, "opened")
				m.GcsReaderCount(3, "closed")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("io_method", "closed")): 8,
				attribute.NewSet(attribute.String("io_method", "opened")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.GcsReaderCount(-5, "closed")
				m.GcsReaderCount(2, "closed")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("io_method", "closed")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["gcs/reader_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "gcs/reader_count metric should not be found")
				return
			}
			require.True(t, ok, "gcs/reader_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestGcsRequestCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "error_type_ABORTED_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_ABORTED_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_ALREADY_EXISTS_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ALREADY_EXISTS", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_AUTHENTICATION_ERROR_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "AUTHENTICATION_ERROR", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_CANCELLED_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CANCELLED", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_CHECKSUM_MISMATCH_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CHECKSUM_MISMATCH", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_CONNECTION_ERROR_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "CONNECTION_ERROR", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_DATA_LOSS_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DATA_LOSS", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_DEADLINE_EXCEEDED_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DEADLINE_EXCEEDED", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_DNS_FAILURE_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "DNS_FAILURE", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_FAILED_PRECONDITION_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "FAILED_PRECONDITION", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_INTERNAL_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INTERNAL", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_INVALID_ARGUMENT_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "INVALID_ARGUMENT", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_NOT_FOUND_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "NOT_FOUND", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_OK_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OK", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_OUT_OF_RANGE_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "OUT_OF_RANGE", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_PERMISSION_DENIED_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "PERMISSION_DENIED", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_RESOURCE_EXHAUSTED_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "RESOURCE_EXHAUSTED", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_TIMEOUT_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TIMEOUT", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_TLS_FAILURE_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "TLS_FAILURE", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_UNAUTHENTICATED_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAUTHENTICATED", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_UNAVAILABLE_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNAVAILABLE", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_UNIMPLEMENTED_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNIMPLEMENTED", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_AbortUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "AbortUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "AbortUpload")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_ComposeObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "ComposeObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "ComposeObjects")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_CopyObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "CopyObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CopyObject")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_CreateAppendableObjectWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "CreateAppendableObjectWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CreateAppendableObjectWriter")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_CreateFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "CreateFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CreateFolder")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_CreateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "CreateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CreateObject")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_CreateObjectChunkWriter",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "CreateObjectChunkWriter")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CreateObjectChunkWriter")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_DeleteFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "DeleteFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "DeleteFolder")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_DeleteObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "DeleteObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "DeleteObject")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_FinalizeUpload",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "FinalizeUpload")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "FinalizeUpload")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_FlushPendingWrites",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "FlushPendingWrites")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "FlushPendingWrites")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_GetFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "GetFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "GetFolder")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_ListObjects",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "ListObjects")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "ListObjects")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_MoveObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "MoveObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "MoveObject")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_MultiRangeDownloader::Add",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "MultiRangeDownloader::Add")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "MultiRangeDownloader::Add")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_NewMultiRangeDownloader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "NewMultiRangeDownloader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "NewMultiRangeDownloader")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_NewReader",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "NewReader")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "NewReader")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_RenameFolder",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "RenameFolder")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "RenameFolder")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_StatObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "StatObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "StatObject")): 5,
			},
		},
		{
			name: "error_type_UNKNOWN_gcs_method_UpdateObject",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "UNKNOWN", "UpdateObject")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "UpdateObject")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(5, "ABORTED", "AbortUpload")
				m.GcsRequestCount(2, "ABORTED", "ComposeObjects")
				m.GcsRequestCount(3, "ABORTED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "AbortUpload")): 8,
				attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "ComposeObjects")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.GcsRequestCount(-5, "ABORTED", "AbortUpload")
				m.GcsRequestCount(2, "ABORTED", "AbortUpload")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "AbortUpload")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["gcs/request_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "gcs/request_count metric should not be found")
				return
			}
			require.True(t, ok, "gcs/request_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestGcsRequestLatencies(t *testing.T) {
	tests := []struct {
		name      string
		latencies []time.Duration
		gcsMethod GcsMethod
	}{
		{
			name:      "gcs_method_AbortUpload",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "AbortUpload",
		},
		{
			name:      "gcs_method_ComposeObjects",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "ComposeObjects",
		},
		{
			name:      "gcs_method_CopyObject",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "CopyObject",
		},
		{
			name:      "gcs_method_CreateAppendableObjectWriter",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "CreateAppendableObjectWriter",
		},
		{
			name:      "gcs_method_CreateFolder",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "CreateFolder",
		},
		{
			name:      "gcs_method_CreateObject",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "CreateObject",
		},
		{
			name:      "gcs_method_CreateObjectChunkWriter",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "CreateObjectChunkWriter",
		},
		{
			name:      "gcs_method_DeleteFolder",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "DeleteFolder",
		},
		{
			name:      "gcs_method_DeleteObject",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "DeleteObject",
		},
		{
			name:      "gcs_method_FinalizeUpload",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "FinalizeUpload",
		},
		{
			name:      "gcs_method_FlushPendingWrites",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "FlushPendingWrites",
		},
		{
			name:      "gcs_method_GetFolder",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "GetFolder",
		},
		{
			name:      "gcs_method_ListObjects",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "ListObjects",
		},
		{
			name:      "gcs_method_MoveObject",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "MoveObject",
		},
		{
			name:      "gcs_method_MultiRangeDownloader::Add",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "MultiRangeDownloader::Add",
		},
		{
			name:      "gcs_method_NewMultiRangeDownloader",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "NewMultiRangeDownloader",
		},
		{
			name:      "gcs_method_NewReader",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "NewReader",
		},
		{
			name:      "gcs_method_RenameFolder",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "RenameFolder",
		},
		{
			name:      "gcs_method_StatObject",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "StatObject",
		},
		{
			name:      "gcs_method_UpdateObject",
			latencies: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond},
			gcsMethod: "UpdateObject",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)
			var totalLatency time.Duration

			for _, latency := range tc.latencies {
				m.GcsRequestLatencies(ctx, latency, tc.gcsMethod)
				totalLatency += latency
			}
			waitForMetricsProcessing()

			metrics := gatherHistogramMetrics(ctx, t, rd)
			metric, ok := metrics["gcs/request_latencies"]
			require.True(t, ok, "gcs/request_latencies metric not found")

			var attrs []attribute.KeyValue
			if tc.gcsMethod != "" {
				attrs = append(attrs, attribute.String("gcs_method", string(tc.gcsMethod)))
			}
			s := attribute.NewSet(attrs...)
			expectedKey := s.Encoded(encoder)
			dp, ok := metric[expectedKey]
			require.True(t, ok, "DataPoint not found for key: %s", expectedKey)
			assert.Equal(t, uint64(len(tc.latencies)), dp.Count)
			assert.Equal(t, totalLatency.Milliseconds(), dp.Sum)
		})
	}
}

func TestGcsRetryCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "retry_error_category_OTHER_ERRORS",
			f: func(m *otelMetrics) {
				m.GcsRetryCount(5, "OTHER_ERRORS")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("retry_error_category", "OTHER_ERRORS")): 5,
			},
		},
		{
			name: "retry_error_category_STALLED_READ_REQUEST",
			f: func(m *otelMetrics) {
				m.GcsRetryCount(5, "STALLED_READ_REQUEST")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("retry_error_category", "STALLED_READ_REQUEST")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.GcsRetryCount(5, "OTHER_ERRORS")
				m.GcsRetryCount(2, "STALLED_READ_REQUEST")
				m.GcsRetryCount(3, "OTHER_ERRORS")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("retry_error_category", "OTHER_ERRORS")): 8,
				attribute.NewSet(attribute.String("retry_error_category", "STALLED_READ_REQUEST")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.GcsRetryCount(-5, "OTHER_ERRORS")
				m.GcsRetryCount(2, "OTHER_ERRORS")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("retry_error_category", "OTHER_ERRORS")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["gcs/retry_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "gcs/retry_count metric should not be found")
				return
			}
			require.True(t, ok, "gcs/retry_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestMetadataCacheReadCount(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "cache_hit_true_entry_status__lookup_detail_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "", "found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "found")): 5,
			},
		},
		{
			name: "cache_hit_true_entry_status__lookup_detail_not_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "", "not_found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "not_found")): 5,
			},
		},
		{
			name: "cache_hit_true_entry_status__lookup_detail_ttl_expired",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "", "ttl_expired")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "ttl_expired")): 5,
			},
		},
		{
			name: "cache_hit_true_entry_status_negative_lookup_detail_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "negative", "found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "found")): 5,
			},
		},
		{
			name: "cache_hit_true_entry_status_negative_lookup_detail_not_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "negative", "not_found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "not_found")): 5,
			},
		},
		{
			name: "cache_hit_true_entry_status_negative_lookup_detail_ttl_expired",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "negative", "ttl_expired")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "ttl_expired")): 5,
			},
		},
		{
			name: "cache_hit_true_entry_status_positive_lookup_detail_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "positive", "found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "found")): 5,
			},
		},
		{
			name: "cache_hit_true_entry_status_positive_lookup_detail_not_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "positive", "not_found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "not_found")): 5,
			},
		},
		{
			name: "cache_hit_true_entry_status_positive_lookup_detail_ttl_expired",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "positive", "ttl_expired")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "ttl_expired")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status__lookup_detail_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "", "found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("lookup_detail", "found")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status__lookup_detail_not_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "", "not_found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("lookup_detail", "not_found")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status__lookup_detail_ttl_expired",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "", "ttl_expired")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("lookup_detail", "ttl_expired")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status_negative_lookup_detail_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "negative", "found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "found")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status_negative_lookup_detail_not_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "negative", "not_found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "not_found")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status_negative_lookup_detail_ttl_expired",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "negative", "ttl_expired")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "ttl_expired")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status_positive_lookup_detail_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "positive", "found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "found")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status_positive_lookup_detail_not_found",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "positive", "not_found")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "not_found")): 5,
			},
		},
		{
			name: "cache_hit_false_entry_status_positive_lookup_detail_ttl_expired",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, false, "positive", "ttl_expired")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "ttl_expired")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(5, true, "", "found")
				m.MetadataCacheReadCount(2, true, "", "not_found")
				m.MetadataCacheReadCount(3, true, "", "found")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "found")): 8,
				attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "not_found")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.MetadataCacheReadCount(-5, true, "", "found")
				m.MetadataCacheReadCount(2, true, "", "found")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "found")): 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["metadata_cache/read_count"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "metadata_cache/read_count metric should not be found")
				return
			}
			require.True(t, ok, "metadata_cache/read_count metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestMetadataCacheSize(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "entry_status_negative",
			f: func(m *otelMetrics) {
				m.MetadataCacheSize(5, "negative")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("entry_status", "negative")): 5,
			},
		},
		{
			name: "entry_status_positive",
			f: func(m *otelMetrics) {
				m.MetadataCacheSize(5, "positive")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("entry_status", "positive")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.MetadataCacheSize(5, "negative")
				m.MetadataCacheSize(2, "positive")
				m.MetadataCacheSize(3, "negative")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("entry_status", "negative")): 8,
				attribute.NewSet(attribute.String("entry_status", "positive")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.MetadataCacheSize(-5, "negative")
				m.MetadataCacheSize(2, "negative")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("entry_status", "negative")): -3},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["metadata_cache/size"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "metadata_cache/size metric should not be found")
				return
			}
			require.True(t, ok, "metadata_cache/size metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}

func TestReadBlockSizes(t *testing.T) {
	ctx := context.Background()
	encoder := attribute.DefaultEncoder()
	m, rd := setupOTel(ctx, t)
	var totalValue int64
	values := []int64{100, 200}

	for _, value := range values {
		m.ReadBlockSizes(ctx, value)
		totalValue += value
	}
	waitForMetricsProcessing()

	metrics := gatherHistogramMetrics(ctx, t, rd)
	metric, ok := metrics["read/block_sizes"]
	require.True(t, ok, "read/block_sizes metric not found")

	s := attribute.NewSet()
	expectedKey := s.Encoded(encoder)
	dp, ok := metric[expectedKey]
	require.True(t, ok, "DataPoint not found for key: %s", expectedKey)
	assert.Equal(t, uint64(len(values)), dp.Count)
	assert.Equal(t, totalValue, dp.Sum)
}

func TestTestUpdownCounter(t *testing.T) {
	ctx := context.Background()
	encoder := attribute.DefaultEncoder()
	m, rd := setupOTel(ctx, t)

	m.TestUpdownCounter(1024)
	m.TestUpdownCounter(2048)
	waitForMetricsProcessing()

	metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
	metric, ok := metrics["test/updown_counter"]
	require.True(t, ok, "test/updown_counter metric not found")
	s := attribute.NewSet()
	assert.Equal(t, map[string]int64{s.Encoded(encoder): 3072}, metric, "Positive increments should be summed.")

	// Test negative increment
	m.TestUpdownCounter(-100)
	waitForMetricsProcessing()

	metrics = gatherNonZeroCounterMetrics(ctx, t, rd)
	metric, ok = metrics["test/updown_counter"]
	require.True(t, ok, "test/updown_counter metric not found after negative increment")
	assert.Equal(t, map[string]int64{s.Encoded(encoder): 2972}, metric, "Negative increment should change the metric value.")
}

func TestTestUpdownCounterWithAttrs(t *testing.T) {
	tests := []struct {
		name     string
		f        func(m *otelMetrics)
		expected map[attribute.Set]int64
	}{
		{
			name: "request_type_attr1",
			f: func(m *otelMetrics) {
				m.TestUpdownCounterWithAttrs(5, "attr1")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("request_type", "attr1")): 5,
			},
		},
		{
			name: "request_type_attr2",
			f: func(m *otelMetrics) {
				m.TestUpdownCounterWithAttrs(5, "attr2")
			},
			expected: map[attribute.Set]int64{
				attribute.NewSet(attribute.String("request_type", "attr2")): 5,
			},
		}, {
			name: "multiple_attributes_summed",
			f: func(m *otelMetrics) {
				m.TestUpdownCounterWithAttrs(5, "attr1")
				m.TestUpdownCounterWithAttrs(2, "attr2")
				m.TestUpdownCounterWithAttrs(3, "attr1")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("request_type", "attr1")): 8,
				attribute.NewSet(attribute.String("request_type", "attr2")): 2,
			},
		},
		{
			name: "negative_increment",
			f: func(m *otelMetrics) {
				m.TestUpdownCounterWithAttrs(-5, "attr1")
				m.TestUpdownCounterWithAttrs(2, "attr1")
			},
			expected: map[attribute.Set]int64{attribute.NewSet(attribute.String("request_type", "attr1")): -3},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			encoder := attribute.DefaultEncoder()
			m, rd := setupOTel(ctx, t)

			tc.f(m)
			waitForMetricsProcessing()

			metrics := gatherNonZeroCounterMetrics(ctx, t, rd)
			metric, ok := metrics["test/updown_counter_with_attrs"]
			if len(tc.expected) == 0 {
				assert.False(t, ok, "test/updown_counter_with_attrs metric should not be found")
				return
			}
			require.True(t, ok, "test/updown_counter_with_attrs metric not found")
			expectedMap := make(map[string]int64)
			for k, v := range tc.expected {
				expectedMap[k.Encoded(encoder)] = v
			}
			assert.Equal(t, expectedMap, metric)
		})
	}
}
