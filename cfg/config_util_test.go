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

package cfg

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_DefaultMaxBackground(t *testing.T) {
	expectedRapid := min(max(12, 2*runtime.NumCPU()), rapidMaxBackground)
	assert.Equal(t, expectedRapid, StorageClassRapid.DefaultMaxBackground())

	expectedStandard := min(max(12, 2*runtime.NumCPU()), nonRapidMaxBackground)
	assert.Equal(t, expectedStandard, StorageClassStandard.DefaultMaxBackground())
}

func Test_DefaultCongestionThreshold(t *testing.T) {
	assert.Equal(t, int64(0), DefaultCongestionThreshold(0))
	assert.Equal(t, int64(9), DefaultCongestionThreshold(12))
	assert.Equal(t, int64(37), DefaultCongestionThreshold(50))
	assert.Equal(t, int64(72), DefaultCongestionThreshold(96))
	assert.Equal(t, int64(144), DefaultCongestionThreshold(192))
}

func Test_DefaultFuseMaxRequestSizeKb(t *testing.T) {
	assert.Equal(t, rapidMaxRequestSizeKb, StorageClassRapid.DefaultFuseMaxRequestSizeKb())
	assert.Equal(t, nonRapidMaxRequestSizeKb, StorageClassStandard.DefaultFuseMaxRequestSizeKb())
}

func Test_DefaultMaxReadAheadKb(t *testing.T) {
	assert.Equal(t, zonalMaxReadAheadKb, BucketTypeZonal.DefaultMaxReadAheadKb())
	assert.Equal(t, rcuMaxReadAheadKb, BucketTypeRCU.DefaultMaxReadAheadKb())
	assert.Equal(t, nonRapidMaxReadAheadKb, BucketTypeFlat.DefaultMaxReadAheadKb())
	assert.Equal(t, nonRapidMaxReadAheadKb, BucketTypeHierarchical.DefaultMaxReadAheadKb())
}

func Test_DefaultMaxParallelDownloads(t *testing.T) {
	assert.GreaterOrEqual(t, DefaultMaxParallelDownloads(), 16)
}

func TestIsFileCacheEnabled(t *testing.T) {
	testCases := []struct {
		name                       string
		config                     *Config
		expectedIsFileCacheEnabled bool
	}{
		{
			name: "Config with CacheDir set and cache size non zero.",
			config: &Config{
				CacheDir: "/tmp/folder/",
				FileCache: FileCacheConfig{
					MaxSizeMb: -1,
				},
			},
			expectedIsFileCacheEnabled: true,
		},
		{
			name:                       "Empty Config.",
			config:                     &Config{},
			expectedIsFileCacheEnabled: false,
		},
		{
			name: "Config with CacheDir unset",
			config: &Config{
				CacheDir: "",
				FileCache: FileCacheConfig{
					MaxSizeMb: -1,
				},
			},
			expectedIsFileCacheEnabled: false,
		},
		{
			name: "Config with CacheDir set and cache size zero.",
			config: &Config{
				CacheDir: "//tmp//folder//",
				FileCache: FileCacheConfig{
					MaxSizeMb: 0,
				},
			},
			expectedIsFileCacheEnabled: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedIsFileCacheEnabled, IsFileCacheEnabled(tc.config))
		})
	}

}

func TestIsParallelDownloadsEnabled(t *testing.T) {
	testCases := []struct {
		name                               string
		config                             *Config
		expectedIsParallelDownloadsEnabled bool
	}{
		{
			name: "Config with file-cache enabled",
			config: &Config{
				CacheDir: "/tmp/folder/",
				FileCache: FileCacheConfig{
					MaxSizeMb: -1,
				},
			},
			expectedIsParallelDownloadsEnabled: false,
		},
		{
			name:                               "Empty Config.",
			config:                             &Config{},
			expectedIsParallelDownloadsEnabled: false,
		},
		{
			name: "Config with file-cache disabled but enable parallel downloads is set.",
			config: &Config{
				CacheDir: "",
				FileCache: FileCacheConfig{
					MaxSizeMb:               -1,
					EnableParallelDownloads: true,
				},
			},
			expectedIsParallelDownloadsEnabled: false,
		},
		{
			name: "Config with file-cache and parallel downloads enabled.",
			config: &Config{
				CacheDir: "//tmp//folder//",
				FileCache: FileCacheConfig{
					MaxSizeMb:               -1,
					EnableParallelDownloads: true,
				},
			},
			expectedIsParallelDownloadsEnabled: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedIsParallelDownloadsEnabled, IsParallelDownloadsEnabled(tc.config))
		})
	}

}

func Test_ListCacheTtlSecsToDuration(t *testing.T) {
	var testCases = []struct {
		testName         string
		ttlInSecs        int64
		expectedDuration time.Duration
	}{
		{"-1", -1, maxSupportedTTL},
		{"0", 0, time.Duration(0)},
		{"max_supported_positive", 9223372036, maxSupportedTTL},
		{"positive", 1, time.Second},
	}

	for _, tt := range testCases {
		t.Run(tt.testName, func(t *testing.T) {
			assert.Equal(t, tt.expectedDuration, ListCacheTTLSecsToDuration(tt.ttlInSecs))
		})
	}
}

func Test_ListCacheTtlSecsToDuration_InvalidCall(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic")
		}
	}()

	// Calling with invalid argument to trigger panic.
	ListCacheTTLSecsToDuration(-3)
}

func TestIsTracingEnabled(t *testing.T) {
	t.Parallel()
	var testCases = []struct {
		testName           string
		traceMode          []string
		traceSamplingRatio float64
		expected           bool
	}{
		{"empty_non_zero_sampling_ratio", []string{}, 0.5, false},
		{"non_empty_non_zero_sampling_ratio", []string{"gcpexporter"}, 0.4, true},
		{"non_empty_zero_sampling_ratio", []string{"gcpexporter"}, 0.0, false},
		{"empty_zero_samping_ratio", []string{}, 0.0, false},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.expected, IsTracingEnabled(&Config{Trace: TraceConfig{
				Exporters:     tc.traceMode,
				SamplingRatio: tc.traceSamplingRatio,
			}}))
		})
	}
}

func TestIsMetricsEnabled(t *testing.T) {
	t.Parallel()
	var testCases = []struct {
		testName string
		m        *MetricsConfig
		enabled  bool
	}{
		{"cloud_metrics_export_interval_set", &MetricsConfig{CloudMetricsExportIntervalSecs: 100}, true},
		{"prom_port_set", &MetricsConfig{PrometheusPort: 10000}, true},
		{"none_set", &MetricsConfig{CloudMetricsExportIntervalSecs: 0, PrometheusPort: 0}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.enabled, IsMetricsEnabled(tc.m))
		})
	}
}

func TestIsGKEEnvironment(t *testing.T) {
	t.Parallel()
	var testCases = []struct {
		testName   string
		mountPoint string
		expected   bool
	}{
		{"non-GKE", "/usr/local/mount-folder", false},
		{"GKE mountpoint", "/dev/fd/", true},
		{"GKE /dev/fd/N", "/dev/fd/8", true},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.expected, IsGKEEnvironment(tc.mountPoint))
		})
	}
}

func TestGetBucketType(t *testing.T) {
	tests := []struct {
		name         string
		hierarchical bool
		zonal        bool
		rcu          bool
		expected     BucketType
	}{
		{
			name:         "Zonal and Hierarchical (zonal takes priority)",
			hierarchical: true,
			zonal:        true,
			expected:     BucketTypeZonal,
		},
		{
			name:         "Rapid Cache Ultra and Hierarchical (Rapid Cache Ultra takes priority)",
			hierarchical: true,
			rcu:          true,
			expected:     BucketTypeRCU,
		},
		{
			name:         "Hierarchical bucket",
			hierarchical: true,
			zonal:        false,
			expected:     BucketTypeHierarchical,
		},
		{
			name:         "Flat bucket",
			hierarchical: false,
			zonal:        false,
			expected:     BucketTypeFlat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetBucketType(tt.hierarchical, tt.zonal, tt.rcu)
			if result != tt.expected {
				t.Errorf("GetBucketType(%v, %v, %v) = %v; want %v",
					tt.hierarchical, tt.zonal, tt.rcu, result, tt.expected)
			}
		})
	}
}

func Test_MaxPagesForRequestSizeKb(t *testing.T) {
	tests := []struct {
		name          string
		requestSizeKb int
		expected      int
	}{
		{"1_KiB", 1, 1},
		{"exact_multiple_16_KiB", 16, ((16 * 1024) + kernelPageSize - 1) / kernelPageSize},
		{"non_exact_multiple", 5, ((5 * 1024) + kernelPageSize - 1) / kernelPageSize},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, MaxPagesForRequestSizeKb(tt.requestSizeKb))
		})
	}
}

func Test_StorageClass(t *testing.T) {
	assert.Equal(t, StorageClassRapid, BucketTypeZonal.StorageClass())
	assert.Equal(t, StorageClassRapid, BucketTypeRCU.StorageClass())
	assert.Equal(t, StorageClassStandard, BucketTypeFlat.StorageClass())
	assert.Equal(t, StorageClassStandard, BucketTypeHierarchical.StorageClass())
}
