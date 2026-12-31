/*
 * Copyright 2026 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package main

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg/shared"
	"go.yaml.in/yaml/v3"
)

const (
	machineTypeGroupRegexPattern = `^[a-z]+(-[a-z0-9]+)*$`
)

var (
	machineTypeGroupRegex = regexp.MustCompile(machineTypeGroupRegexPattern)
)

type Param struct {
	FlagName           string `yaml:"flag-name"`
	Shorthand          string
	Type               string
	DefaultValue       string `yaml:"default"`
	ConfigPath         string `yaml:"config-path"`
	IsDeprecated       bool   `yaml:"deprecated"`
	DeprecationWarning string `yaml:"deprecation-warning"`
	Usage              string
	HideFlag           bool                      `yaml:"hide-flag"`
	HideShorthand      bool                      `yaml:"hide-shorthand"`
	Optimizations      *shared.OptimizationRules `yaml:"optimizations,omitempty"`
	ProtoTag           int                       `yaml:"proto-tag"`
	ProtoType          string                    `yaml:"-"`
	ProtoFieldName     string                    `yaml:"-"`
}

// ParamsYAML mirrors the params.yaml file itself.
type ParamsYAML struct {
	RetiredParams     []int               `yaml:"retired-params"`
	Params            []Param             `yaml:"params"`
	MachineTypeGroups map[string][]string `yaml:"machine-type-groups"`
}

func parseParamsYAMLStr(paramsYAMLStr string) (paramsYAML ParamsYAML, err error) {
	dec := yaml.NewDecoder(strings.NewReader(paramsYAMLStr))
	dec.KnownFields(true)
	if err = dec.Decode(&paramsYAML); err != nil {
		return ParamsYAML{}, err
	}
	if err = validateParams(paramsYAML.Params); err != nil {
		return ParamsYAML{}, err
	}
	if err = validateMachineTypeGroups(paramsYAML.MachineTypeGroups); err != nil {
		return ParamsYAML{}, err
	}
	if err = validateProtoTags(paramsYAML.Params, paramsYAML.RetiredParams); err != nil {
		return ParamsYAML{}, err
	}
	if err = populateProtoMetadata(paramsYAML.Params); err != nil {
		return ParamsYAML{}, err
	}
	return paramsYAML, nil
}

var supportedDataTypes = []string{
	"int", "float64", "bool", "string", "duration", "octal", "[]int",
	"[]string", "logSeverity", "protocol", "resolvedPath", "directPathStrategy", "rapidWriteStrategy",
}

func isValidDataType(dt string) bool {
	return slices.Contains(supportedDataTypes, dt)
}

var highRiskTextTypes = map[string]bool{
	"string":       true,
	"resolvedPath": true,
	"[]string":     true,
}

// whitelistedTextConfigPaths lists the free-text params sent as raw strings
// instead of is_<name>_set booleans. The generated ToProto caps their values at
// MaxProtoStringLen bytes (see templates/config_proto_mapper.tpl).
var whitelistedTextConfigPaths = map[string]bool{
	"profile":      true,
	"machine-type": true,
}

func computeProtoMetadata(configPath string, paramType string) (protoType, protoFieldName string, err error) {
	name := strings.ReplaceAll(strings.ReplaceAll(configPath, ".", "_"), "-", "_")
	if highRiskTextTypes[paramType] && !whitelistedTextConfigPaths[configPath] {
		return "bool", fmt.Sprintf("is_%s_set", name), nil
	}
	switch paramType {
	case "bool":
		return "bool", name, nil
	case "int":
		return "sint64", name, nil
	case "octal":
		return "int32", name, nil
	case "duration":
		return "int64", name, nil // Mapped as nanoseconds
	case "float64":
		return "double", name, nil
	case "string", "protocol", "directPathStrategy", "logSeverity", "rapidWriteStrategy":
		return "string", name, nil
	case "[]int":
		return "repeated sint64", name, nil
	default:
		return "", "", fmt.Errorf("unknown configuration type [%s] declared for config-path [%s]", paramType, configPath)
	}
}

// populateProtoMetadata maps YAML types to Flat Protobuf types, converting high-risk text strings to booleans for telemetry privacy.
func populateProtoMetadata(params []Param) error {
	for i := range params {
		param := &params[i]
		if param.ConfigPath == "" {
			continue
		}
		protoType, protoFieldName, err := computeProtoMetadata(param.ConfigPath, param.Type)
		if err != nil {
			return err
		}
		param.ProtoType = protoType
		param.ProtoFieldName = protoFieldName
	}
	return nil
}

func validateProtoTags(params []Param, retiredTags []int) error {
	assignedTagsMap := make(map[int]string, len(params)+len(retiredTags))
	maxTag := 0

	// 1. Validate retired tags.
	for _, tag := range retiredTags {
		if tag <= 0 {
			return fmt.Errorf("retired proto-tag %d is invalid (must be > 0)", tag)
		}
		if conflictingParam, exists := assignedTagsMap[tag]; exists {
			return fmt.Errorf("duplicate proto-tag %d found for retired-tag and %q", tag, conflictingParam)
		}
		assignedTagsMap[tag] = fmt.Sprintf("retired-tag %d", tag)
		if tag > maxTag {
			maxTag = tag
		}
	}

	// 2. Validate active params.
	for _, param := range params {
		if param.ConfigPath == "" {
			if param.ProtoTag != 0 {
				return fmt.Errorf("parameter %q without config-path must not have proto-tag set", param.FlagName)
			}
			continue
		}

		tag := param.ProtoTag
		if tag <= 0 {
			return fmt.Errorf("parameter %q with config-path %q has invalid proto-tag %d (must be > 0)", param.FlagName, param.ConfigPath, tag)
		}

		if conflictingParam, exists := assignedTagsMap[tag]; exists {
			return fmt.Errorf("duplicate proto-tag %d found for parameter %q and %q", tag, param.FlagName, conflictingParam)
		}
		assignedTagsMap[tag] = param.FlagName
		if tag > maxTag {
			maxTag = tag
		}
	}

	// 3. Contiguity check: ensure all tags from 1 to maxTag are accounted for.
	// A flag cherry-picked from master to a release branch keeps its master
	// proto-tag. If that skips newer master tags, add them to retired-params on
	// the release branch.
	if len(assignedTagsMap) == maxTag {
		return nil
	}
	for tag := 1; tag <= len(assignedTagsMap)+1; tag++ {
		if _, isAssigned := assignedTagsMap[tag]; !isAssigned {
			return fmt.Errorf("missing proto-tag %d in sequence 1..%d", tag, maxTag)
		}
	}

	return nil
}

func parseParamsYAML() (ParamsYAML, error) {
	buf, err := os.ReadFile(*paramsFile)
	if err != nil {
		return ParamsYAML{}, err
	}
	return parseParamsYAMLStr(string(buf))
}

func checkFlagName(name string) error {
	if name == "" {
		return fmt.Errorf("flag-name cannot be empty")
	}

	// A valid name should contain only lower-case characters and numbers with hyphens as
	// separators. It must start with an alphabet and end with an alphanumeric character.
	regex := `^[a-z][a-z0-9]*([-_][a-z0-9]+)*$`
	if matched, _ := regexp.MatchString(regex, name); !matched {
		return fmt.Errorf("flag-name %q does not conform to the regex: %s", name, regex)
	}
	return nil
}

func validateParam(param Param, paramsByConfigPath map[string]Param) error {
	if err := checkFlagName(param.FlagName); err != nil {
		return err
	}
	if param.IsDeprecated && param.DeprecationWarning == "" {
		return fmt.Errorf("param %s is marked deprecated but deprecation-warning is not set", param.FlagName)
	}

	if param.ConfigPath == "" && !param.IsDeprecated {
		return fmt.Errorf("config-path is empty for flag-name: %s", param.FlagName)
	}
	for k, v := range map[string]string{
		"flag-name": param.FlagName,
		"usage":     param.Usage,
		"type":      param.Type,
	} {
		if v == "" {
			return fmt.Errorf("%s is empty for flag-name: %s", k, param.FlagName)
		}
	}

	// Validate the data type.
	if !isValidDataType(param.Type) {
		return fmt.Errorf("unsupported datatype: %s", param.Type)
	}

	// Validate bucket-based optimizations if present.
	if param.Optimizations != nil {
		validBucketTypes := []string{"zonal", "hierarchical", "flat", "rcu"}
		seenBucketTypes := make(map[string]bool)
		for _, bto := range param.Optimizations.BucketTypeOptimization {
			if len(bto.BucketTypes) == 0 {
				return fmt.Errorf("bucket-type list is empty for flag %s", param.FlagName)
			}
			for _, bt := range bto.BucketTypes {
				if !slices.Contains(validBucketTypes, bt) {
					return fmt.Errorf("invalid bucket-type %q for flag %s; must be one of: %v",
						bt, param.FlagName, validBucketTypes)
				}
				ruleKey := bt
				if len(bto.Conditions) > 0 {
					var b strings.Builder
					b.WriteString(bt)
					for _, k := range slices.Sorted(maps.Keys(bto.Conditions)) {
						targetParam, ok := paramsByConfigPath[k]
						if !ok {
							return fmt.Errorf("unknown condition config-path %q in optimization for flag %s", k, param.FlagName)
						}
						// Only reject targets with bucket-type optimizations. In production,
						// ApplyOptimizations runs twice: cmd/root.go applies profile/machine rules
						// first (no BucketType), then internal/fs/fs.go applies bucket-type rules.
						// Callers must keep this two-pass order because a single call processes one
						// flag at a time (profile -> machine -> bucket-type) in flag-name order, so an
						// earlier flag's bucket-type condition would run before a later flag's
						// profile/machine rule.
						if targetParam.Optimizations != nil && len(targetParam.Optimizations.BucketTypeOptimization) > 0 {
							return fmt.Errorf("condition config-path %q in optimization for flag %s cannot reference a parameter that has bucket-type optimizations", k, param.FlagName)
						}
						fmt.Fprintf(&b, ";%s=%v", k, bto.Conditions[k])
					}
					ruleKey = b.String()
				}
				if seenBucketTypes[ruleKey] || seenBucketTypes[bt] {
					return fmt.Errorf("duplicate bucket-type %q for flag %s", ruleKey, param.FlagName)
				}
				seenBucketTypes[ruleKey] = true
			}
		}
	}

	return nil
}

func isSorted(params []Param) error {
	if len(params) == 0 {
		return nil
	}
	prev := params[0]
	for _, next := range params[1:] {
		if (next.ConfigPath != "" && (prev.ConfigPath == "" || prev.ConfigPath > next.ConfigPath)) ||
			(next.ConfigPath == "" && prev.ConfigPath == "" && prev.FlagName > next.FlagName) {
			return fmt.Errorf("params.yaml is not sorted - flag: %s is at an incorrect position. Please refer to the documentation in params.yaml to know how to sort", next.FlagName)
		}
		prev = next
	}
	return nil
}

func validateParams(params []Param) error {
	if err := isSorted(params); err != nil {
		return fmt.Errorf("incorrect sorting order detected: %w", err)
	}
	if _, err := validateForDuplicates(params, func(param Param) string { return param.FlagName }); err != nil {
		return fmt.Errorf("duplicate flag names found: %w", err)
	}
	paramsByConfigPath, err := validateForDuplicates(params, func(param Param) string { return param.ConfigPath })
	if err != nil {
		return fmt.Errorf("duplicate config-paths found: %w", err)
	}
	for _, param := range params {
		err := validateParam(param, paramsByConfigPath)
		if err != nil {
			return err
		}
	}
	return nil
}

func validateForDuplicates(params []Param, fn func(param Param) string) (map[string]Param, error) {
	lookup := make(map[string]Param)
	for _, p := range params {
		value := fn(p)
		if value == "" {
			continue
		}
		if _, ok := lookup[value]; ok {
			return nil, fmt.Errorf("%s is present more than once", value)
		}
		lookup[value] = p
	}
	return lookup, nil
}

// validateMachineTypeGroups validates the machine-type-groups map.
func validateMachineTypeGroups(groups map[string][]string) error {
	// Temporary map to check if a machine-type belong to multiple groups.
	machineTypeToGroupMap := make(map[string]string)
	// Note: We can't easily validate that the group names themselves are sorted
	// in the YAML file because Go maps do not preserve insertion order. This
	// should be enforced through code reviews or a linter.
	for groupName, machineTypes := range groups {
		// 1. Validate group name format (e.g., kebab-case).
		if !machineTypeGroupRegex.MatchString(groupName) {
			return fmt.Errorf("group name %q does not conform to machineTypeGroupRegexPattern: %q", groupName, machineTypeGroupRegexPattern)
		}

		if len(machineTypes) == 0 {
			return fmt.Errorf("group %q must contain at least one machine type", groupName)
		}

		// 2. Validate machine types within the group are sorted and unique.
		if !slices.IsSorted(machineTypes) {
			return fmt.Errorf("machine types in group %q are not sorted alphabetically", groupName)
		}
		if err := validateForDuplicatesInSortedSlice(machineTypes); err != nil {
			return fmt.Errorf("duplicate machine type found in group %q: %w", groupName, err)
		}
		// Check for cross-group uniqueness for each machine type.
		for _, machineType := range machineTypes {
			if existingGroup, ok := machineTypeToGroupMap[machineType]; ok {
				return fmt.Errorf(
					"machine type %q cannot be in multiple groups; it is in both %q and %q",
					machineType,
					existingGroup,
					groupName,
				)
			}
			machineTypeToGroupMap[machineType] = groupName
		}
	}

	return nil
}

// validateForDuplicatesInSortedSlice is a helper to check for duplicates in an already sorted string slice.
func validateForDuplicatesInSortedSlice(items []string) error {
	for i, item := range items {
		if item == "" {
			return fmt.Errorf("item cannot be an empty string")
		}
		if i > 0 && item == items[i-1] {
			return fmt.Errorf("%q is present more than once", item)
		}
	}
	return nil
}
