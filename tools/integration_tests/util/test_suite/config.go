// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package test_suite

import (
	"fmt"
	"log"
	"os"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// BucketType represents the 'compatible' field.
type BucketType struct {
	Flat  bool `yaml:"flat"`
	Hns   bool `yaml:"hns"`
	Zonal bool `yaml:"zonal"`
}

// TestConfig represents the common configuration for test packages.
type TestConfig struct {
	GKEMountedDirectory              string `yaml:"mounted_directory"`
	GKEMountedDirectorySecondary     string `yaml:"mounted_directory_secondary"`
	GCSFuseMountedDirectory          string
	GCSFuseMountedDirectorySecondary string
	TestBucket                       string `yaml:"test_bucket"`
	LogFile                          string
	Configs                          []ConfigItem `yaml:"configs"`
	OnlyDir                          string       `yaml:"only_dir,omitempty"`
}

// RcuZoneConfig defines whether to run in the same or different zone for Rapid Cache Ultra.
type RcuZoneConfig struct {
	SameZone      bool `yaml:"same_zone"`
	DifferentZone bool `yaml:"different_zone"`
}

// RunOnRcuConfig defines the Rapid Cache Ultra execution configurations and specific flags.
type RunOnRcuConfig struct {
	Flat RcuZoneConfig `yaml:"flat"`
	Hns  RcuZoneConfig `yaml:"hns"`
}

// ConfigItem defines the variable parts of each test run.
type ConfigItem struct {
	Flags          []string        `yaml:"flags"`
	SecondaryFlags []string        `yaml:"secondary_flags"`
	Compatible     map[string]bool `yaml:"compatible"`
	Run            string          `yaml:"run,omitempty"`
	Skip           []string        `yaml:"skip,omitempty"`
	RunOnGKE       bool            `yaml:"run_on_gke"`
	RunOnRcu       RunOnRcuConfig  `yaml:"run_on_rcu"`
	TPC            bool            `yaml:"tpc,omitempty"`
}

// UnmarshalYAML validates flags during YAML unmarshaling without needing reflection.
func (c *ConfigItem) UnmarshalYAML(value *yaml.Node) error {
	type alias ConfigItem
	var item alias
	if err := value.Decode(&item); err != nil {
		return err
	}
	for _, flagString := range item.Flags {
		if strings.IndexFunc(flagString, unicode.IsSpace) != -1 {
			return fmt.Errorf("invalid flag string %q in test_config.yaml: flags must not contain whitespace. Separate flags using commas without whitespace", flagString)
		}
	}
	for _, flagString := range item.SecondaryFlags {
		if strings.IndexFunc(flagString, unicode.IsSpace) != -1 {
			return fmt.Errorf("invalid secondary flag string %q in test_config.yaml: flags must not contain whitespace. Separate flags using commas without whitespace", flagString)
		}
	}
	*c = ConfigItem(item)
	return nil
}

// Config holds all test configurations parsed from the YAML file.
type Config struct {
	ImplicitDir           []TestConfig `yaml:"implicit_dir"`
	ExplicitDir           []TestConfig `yaml:"explicit_dir"`
	ListLargeDir          []TestConfig `yaml:"list_large_dir"`
	WriteLargeFiles       []TestConfig `yaml:"write_large_files"`
	Operations            []TestConfig `yaml:"operations"`
	ReadLargeFiles        []TestConfig `yaml:"read_large_files"`
	ReadOnly              []TestConfig `yaml:"readonly"`
	ReadCache             []TestConfig `yaml:"read_cache"`
	RenameDirLimit        []TestConfig `yaml:"rename_dir_limit"`
	Gzip                  []TestConfig `yaml:"gzip"`
	LocalFile             []TestConfig `yaml:"local_file"`
	LogRotation           []TestConfig `yaml:"log_rotation"`
	ManagedFolders        []TestConfig `yaml:"managed_folders"`
	ConcurrentOperations  []TestConfig `yaml:"concurrent_operations"`
	Benchmarking          []TestConfig `yaml:"benchmarking"`
	BufferedRead          []TestConfig `yaml:"buffered_read"`
	StaleHandle           []TestConfig `yaml:"stale_handle"`
	StreamingWrites       []TestConfig `yaml:"streaming_writes"`
	InactiveStreamTimeout []TestConfig `yaml:"inactive_stream_timeout"`
	CloudProfiler         []TestConfig `yaml:"cloud_profiler"`
	KernelListCache       []TestConfig `yaml:"kernel_list_cache"`
	ReadDirPlus           []TestConfig `yaml:"readdirplus"`
	DentryCache           []TestConfig `yaml:"dentry_cache"`
	RequesterPaysBucket   []TestConfig `yaml:"requester_pays_bucket"`
	ReadGCSAlgo           []TestConfig `yaml:"read_gcs_algo"`
	Interrupt             []TestConfig `yaml:"interrupt"`
	UnfinalizedObject     []TestConfig `yaml:"unfinalized_object"`
	RapidOperations       []TestConfig `yaml:"rapid_operations"`
	MountTimeout          []TestConfig `yaml:"mount_timeout"`
	Monitoring            []TestConfig `yaml:"monitoring"`
	FlagOptimizations     []TestConfig `yaml:"flag_optimizations"`
	UnsupportedPath       []TestConfig `yaml:"unsupported_path"`
	SymlinkHandling       []TestConfig `yaml:"symlink_handling"`
	SharedChunkCache      []TestConfig `yaml:"shared_chunk_cache"`
	ReadonlyCreds         []TestConfig `yaml:"readonly_creds"`
	ReleaseVersion        []TestConfig `yaml:"release_version"`
	Mounting              []TestConfig `yaml:"mounting"`
	NegativeStatCache     []TestConfig `yaml:"negative_stat_cache"`
	OtelExporter          []TestConfig `yaml:"otel_exporter"`
}

// ReadConfigFile returns a Config struct from the YAML file.
func ReadConfigFile(configFilePath string) Config {
	var cfg Config
	if configFilePath != "" {
		configData, err := os.ReadFile(configFilePath)
		if err != nil {
			log.Fatalf("could not read config file %q: %v", configFilePath, err)
		}
		expandedYaml := os.ExpandEnv(string(configData))
		if err := yaml.Unmarshal([]byte(expandedYaml), &cfg); err != nil {
			log.Fatalf("Failed to parse config YAML: %v", err)
		}
	}

	return cfg
}
