/**
 * Copyright 2025 Comcast Cable Communications Management, LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * SPDX-License-Identifier: Apache-2.0
 */
package xconfadmin

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/stepherg/devicemgr/internal/domain"
)

// Telemetry V1 Transformations

// DomainRuleToXConfRule converts a domain.TelemetryRule to xconfadmin TelemetryRule
func DomainRuleToXConfRule(domainRule *domain.TelemetryRule) *TelemetryRule {
	if domainRule == nil {
		return nil
	}

	xconfRule := &TelemetryRule{
		ID:               domainRule.ID,
		Name:             domainRule.Name,
		ApplicationType:  "stb", // XConf expects lowercase
		BoundTelemetryID: domainRule.ProfileID,
		Negated:          false,
	}

	// Convert conditions to xconfadmin Rule format
	if len(domainRule.Conditions) > 0 {
		xconfRule.CompoundParts = buildCompoundPartsFromConditions(domainRule.Conditions)
	}

	return xconfRule
}

// XConfRuleToDomainRule converts xconfadmin TelemetryRule to domain.TelemetryRule
func XConfRuleToDomainRule(xconfRule *TelemetryRule) *domain.TelemetryRule {
	if xconfRule == nil {
		return nil
	}

	domainRule := &domain.TelemetryRule{
		ID:        xconfRule.ID,
		Name:      xconfRule.Name,
		Type:      "permanent",
		ProfileID: xconfRule.BoundTelemetryID,
		Active:    true,
		Priority:  0,
	}

	// Parse CompoundParts conditions back to domain Conditions
	if len(xconfRule.CompoundParts) > 0 {
		domainRule.Conditions = extractConditionsFromCompoundParts(xconfRule.CompoundParts)
	}

	return domainRule
}

// DomainProfileToXConfProfile converts domain.TelemetryProfile to xconfadmin TelemetryProfile
func DomainProfileToXConfProfile(domainProfile *domain.TelemetryProfile) *TelemetryProfile {
	if domainProfile == nil {
		return nil
	}

	// Map upload interval (seconds) to XConf cron schedule:
	// - if 0 or negative: "0" (disabled/one-shot)
	// - if > 0: use minutes granularity as "*/M * * * *"
	schedule := "0"
	if domainProfile.UploadInterval > 0 {
		minutes := int(math.Ceil(float64(domainProfile.UploadInterval) / 60.0))
		if minutes < 1 {
			minutes = 1
		}
		schedule = fmt.Sprintf("*/%d * * * *", minutes)
	}

	xconfProfile := &TelemetryProfile{
		ID:               domainProfile.ID,
		Name:             domainProfile.Name,
		UploadRepository: domainProfile.UploadURL,
		UploadProtocol:   domainProfile.UploadProtocol,
		ApplicationType:  "STB",
		Schedule:         schedule,
	}

	// Convert telemetry elements if needed
	xconfProfile.TelemetryProfile = []TelemetryElement{}

	return xconfProfile
}

// XConfProfileToDomainProfile converts xconfadmin TelemetryProfile to domain.TelemetryProfile
func XConfProfileToDomainProfile(xconfProfile *TelemetryProfile) *domain.TelemetryProfile {
	if xconfProfile == nil {
		return nil
	}

	domainProfile := &domain.TelemetryProfile{
		ID:             xconfProfile.ID,
		Name:           xconfProfile.Name,
		UploadURL:      xconfProfile.UploadRepository,
		UploadProtocol: xconfProfile.UploadProtocol,
	}

	// Parse upload interval from schedule
	if xconfProfile.Schedule != "" {
		var interval int
		fmt.Sscanf(xconfProfile.Schedule, "%d", &interval)
		domainProfile.UploadInterval = interval
	}

	// Set default retry policy if not present
	if domainProfile.RetryPolicy == nil {
		domainProfile.RetryPolicy = &domain.RetryPolicy{
			MaxRetries:      3,
			InitialInterval: 30,
			MaxInterval:     300,
			Multiplier:      2.0,
		}
	}

	return domainProfile
}

// DomainProfileToXConfPermanentProfile converts domain.TelemetryProfile to xconfadmin PermanentTelemetryProfile (v1 canonical)
func DomainProfileToXConfPermanentProfile(domainProfile *domain.TelemetryProfile) *PermanentTelemetryProfile {
	if domainProfile == nil {
		return nil
	}

	// Map upload interval to cron schedule as above
	schedule := "0"
	if domainProfile.UploadInterval > 0 {
		minutes := int(math.Ceil(float64(domainProfile.UploadInterval) / 60.0))
		if minutes < 1 {
			minutes = 1
		}
		schedule = fmt.Sprintf("*/%d * * * *", minutes)
	}

	// XConf allows null name but rejects empty string - use pointer
	var name *string
	if domainProfile.Name != "" {
		name = &domainProfile.Name
	}

	// XConf requires at least one telemetry element in the profile
	// Since our domain model doesn't expose elements yet, provide a minimal default
	telemetryElements := []TelemetryElement{
		{
			Header:           "DeviceInfo",
			Content:          "Device.DeviceInfo.SoftwareVersion",
			Type:             "<message_bus>",
			PollingFrequency: "0",
			Component:        "",
		},
	}

	return &PermanentTelemetryProfile{
		ID:               domainProfile.ID,
		Name:             name,
		TelemetryProfile: telemetryElements,
		Schedule:         schedule,
		UploadRepository: domainProfile.UploadURL,
		UploadProtocol:   domainProfile.UploadProtocol,
		ApplicationType:  "stb", // XConf expects lowercase
	}
}

// XConfPermanentProfileToDomainProfile converts xconfadmin PermanentTelemetryProfile to domain.TelemetryProfile
func XConfPermanentProfileToDomainProfile(xconfProfile *PermanentTelemetryProfile) *domain.TelemetryProfile {
	if xconfProfile == nil {
		return nil
	}

	// Dereference Name pointer if not nil
	name := ""
	if xconfProfile.Name != nil {
		name = *xconfProfile.Name
	}

	domainProfile := &domain.TelemetryProfile{
		ID:             xconfProfile.ID,
		Name:           name,
		UploadURL:      xconfProfile.UploadRepository,
		UploadProtocol: xconfProfile.UploadProtocol,
	}

	// Attempt to parse schedule back into an approximate interval in seconds
	if xconfProfile.Schedule != "" && xconfProfile.Schedule != "0" {
		var minutes int
		// Expected like "*/N * * * *"
		if _, err := fmt.Sscanf(xconfProfile.Schedule, "*/%d * * * *", &minutes); err == nil && minutes > 0 {
			domainProfile.UploadInterval = minutes * 60
		}
	}

	if domainProfile.RetryPolicy == nil {
		domainProfile.RetryPolicy = &domain.RetryPolicy{
			MaxRetries:      3,
			InitialInterval: 30,
			MaxInterval:     300,
			Multiplier:      2.0,
		}
	}

	return domainProfile
}

// Telemetry V2 Transformations

// DomainRuleToXConfTwoRule converts a domain.TelemetryRule to xconfadmin TelemetryTwoRule
func DomainRuleToXConfTwoRule(domainRule *domain.TelemetryRule) *TelemetryTwoRule {
	if domainRule == nil {
		return nil
	}

	xconfRule := &TelemetryTwoRule{
		ID:              domainRule.ID,
		Name:            domainRule.Name,
		ApplicationType: "stb", // XConf expects lowercase
		Negated:         false,
		CompoundParts:   []*Rule{}, // Empty array for v2
	}

	// V2 supports multiple profile bindings
	if domainRule.ProfileID != "" {
		xconfRule.BoundTelemetryIDs = []string{domainRule.ProfileID}
	}

	// Convert conditions to a single XConf Condition (V2 uses Condition, not CompoundParts)
	if len(domainRule.Conditions) > 0 {
		// Use the first condition to build the XConf Condition
		// XConf v2 uses a single condition with freeArg/fixedArg/operation
		for key, value := range domainRule.Conditions {
			xconfRule.Condition = &Condition{
				FreeArg: &FreeArg{
					Type: "STRING",
					Name: key,
				},
				Operation: "IS",
				FixedArg: &FixedArg{
					Bean: &FixedArgBean{
						Value: map[string]string{
							"java.lang.String": fmt.Sprintf("%v", value),
						},
					},
				},
			}
			break // Only use first condition for now
		}
	}

	return xconfRule
}

// XConfTwoRuleToDomainRule converts xconfadmin TelemetryTwoRule to domain.TelemetryRule
func XConfTwoRuleToDomainRule(xconfRule *TelemetryTwoRule) *domain.TelemetryRule {
	if xconfRule == nil {
		return nil
	}

	domainRule := &domain.TelemetryRule{
		ID:       xconfRule.ID,
		Name:     xconfRule.Name,
		Type:     "permanent",
		Active:   true,
		Priority: 0,
	}

	// Use first profile ID if available
	if len(xconfRule.BoundTelemetryIDs) > 0 {
		domainRule.ProfileID = xconfRule.BoundTelemetryIDs[0]
	}

	// Parse Condition back to domain Conditions (V2 uses single Condition)
	if xconfRule.Condition != nil && xconfRule.Condition.FreeArg != nil {
		domainRule.Conditions = make(map[string]interface{})
		conditionName := xconfRule.Condition.FreeArg.Name
		conditionValue := ""

		// Extract value from FixedArg
		if xconfRule.Condition.FixedArg != nil && xconfRule.Condition.FixedArg.Bean != nil {
			if valueMap, ok := xconfRule.Condition.FixedArg.Bean.Value.(map[string]interface{}); ok {
				if javaString, ok := valueMap["java.lang.String"].(string); ok {
					conditionValue = javaString
				}
			}
		}

		domainRule.Conditions[conditionName] = conditionValue
	}

	return domainRule
}

// DomainProfileToXConfTwoProfile converts domain.TelemetryProfile to xconfadmin TelemetryTwoProfile
func DomainProfileToXConfTwoProfile(domainProfile *domain.TelemetryProfile) *TelemetryTwoProfile {
	if domainProfile == nil {
		return nil
	}

	// Set defaults for required fields
	interval := domainProfile.UploadInterval
	if interval <= 0 {
		interval = 60 // Default to 60 seconds if not specified
	}

	// XConf v2 only accepts "HTTP" protocol in jsonconfig, regardless of actual transport security
	// The URL scheme (https://) determines the actual transport protocol used
	protocol := "HTTP"

	uploadURL := domainProfile.UploadURL
	if uploadURL == "" {
		uploadURL = "https://telemetry.example.com/upload"
	}

	// XConf v2 uses a jsonconfig field containing a JSON string with the telemetry profile
	// Create a minimal valid configuration using proper JSON marshaling
	configData := map[string]interface{}{
		"Version":           "0.1",
		"Protocol":          protocol,
		"EncodingType":      "JSON",
		"ReportingInterval": interval,
		"TimeReference":     "0001-01-01T00:00:00Z",
		"Parameter": []map[string]string{
			{"type": "dataModel", "reference": "Profile.Name"},
			{"type": "dataModel", "reference": "Profile.Version"},
		},
		"HTTP": map[string]interface{}{
			"URL":                 uploadURL,
			"Compression":         "None",
			"Method":              "POST",
			"RequestURIParameter": []string{},
		},
		"JSONEncoding": map[string]string{
			"ReportFormat":    "NameValuePair",
			"ReportTimestamp": "None",
		},
	}

	jsonConfigBytes, err := json.Marshal(configData)
	if err != nil {
		// Fallback to empty config if marshaling fails
		jsonConfigBytes = []byte("{}")
	}

	xconfProfile := &TelemetryTwoProfile{
		ID:              domainProfile.ID,
		Name:            domainProfile.Name,
		ApplicationType: "stb", // XConf expects lowercase
		JsonConfig:      string(jsonConfigBytes),
	}

	return xconfProfile
}

// XConfTwoProfileToDomainProfile converts xconfadmin TelemetryTwoProfile to domain.TelemetryProfile
func XConfTwoProfileToDomainProfile(xconfProfile *TelemetryTwoProfile) *domain.TelemetryProfile {
	if xconfProfile == nil {
		return nil
	}

	// Parse the jsonconfig to extract relevant fields
	var config map[string]interface{}
	url := ""
	protocol := "HTTP"
	interval := 300

	if xconfProfile.JsonConfig != "" {
		if err := json.Unmarshal([]byte(xconfProfile.JsonConfig), &config); err == nil {
			if httpConfig, ok := config["HTTP"].(map[string]interface{}); ok {
				if urlVal, ok := httpConfig["URL"].(string); ok {
					url = urlVal
				}
			}
			if protocolVal, ok := config["Protocol"].(string); ok {
				protocol = protocolVal
			}
			if intervalVal, ok := config["ReportingInterval"].(float64); ok {
				interval = int(intervalVal)
			}
		}
	}

	domainProfile := &domain.TelemetryProfile{
		ID:             xconfProfile.ID,
		Name:           xconfProfile.Name,
		UploadURL:      url,
		UploadProtocol: protocol,
		UploadInterval: interval,
	}

	// Set default retry policy if not present
	if domainProfile.RetryPolicy == nil {
		domainProfile.RetryPolicy = &domain.RetryPolicy{
			MaxRetries:      3,
			InitialInterval: 30,
			MaxInterval:     300,
			Multiplier:      2.0,
		}
	}

	return domainProfile
}

// Helper functions

// buildRuleFromConditions converts domain conditions map to xconfadmin Rule
// buildCompoundPartsFromConditions converts domain conditions to XConf compound parts
func buildCompoundPartsFromConditions(conditions map[string]interface{}) []*Rule {
	if len(conditions) == 0 {
		return nil
	}

	// Build compound parts array (each condition becomes a part)
	compoundParts := make([]*Rule, 0, len(conditions))
	for field, value := range conditions {
		// XConf expects typed bean values like {"java.lang.String": "val"} for strings
		var beanValue interface{} = value
		if str, ok := value.(string); ok {
			beanValue = map[string]interface{}{"java.lang.String": str}
		}
		compoundParts = append(compoundParts, &Rule{
			Negated: false,
			Condition: &Condition{
				FreeArg: &FreeArg{
					Type: "STRING",
					Name: field,
				},
				FixedArg: &FixedArg{
					Bean: &FixedArgBean{
						Value: beanValue,
					},
				},
				Operation: "IS",
			},
		})
	}

	return compoundParts
}

// extractConditionsFromCompoundParts parses xconfadmin compound parts to domain Conditions map
func extractConditionsFromCompoundParts(compoundParts []*Rule) map[string]interface{} {
	if len(compoundParts) == 0 {
		return map[string]interface{}{}
	}

	conditions := make(map[string]interface{})

	// Extract each condition from compound parts
	for _, part := range compoundParts {
		if part.Condition != nil && part.Condition.FreeArg != nil {
			field := part.Condition.FreeArg.Name
			var value interface{}
			if part.Condition.FixedArg != nil && part.Condition.FixedArg.Bean != nil {
				value = part.Condition.FixedArg.Bean.Value
				// Unwrap typed values like {"java.lang.String": "val"}
				if m, ok := value.(map[string]interface{}); ok {
					if str, ok := m["java.lang.String"].(string); ok {
						value = str
					}
				}
			}
			conditions[field] = value
		}
	}

	return conditions
}

// extractConditionsFromRule parses xconfadmin Rule back to domain Conditions map
func extractConditionsFromRule(rule *Rule) map[string]interface{} {
	if rule == nil {
		return map[string]interface{}{}
	}

	conditions := make(map[string]interface{})

	// Single condition
	if rule.Condition != nil {
		field := rule.Condition.FreeArg.Name
		var value interface{}
		if rule.Condition.FixedArg != nil && rule.Condition.FixedArg.Bean != nil {
			value = rule.Condition.FixedArg.Bean.Value
		}
		conditions[field] = value
	}

	// Compound conditions
	if len(rule.CompoundParts) > 0 {
		for _, part := range rule.CompoundParts {
			if part.Condition != nil {
				field := part.Condition.FreeArg.Name
				var value interface{}
				if part.Condition.FixedArg != nil && part.Condition.FixedArg.Bean != nil {
					value = part.Condition.FixedArg.Bean.Value
				}
				conditions[field] = value
			}
		}
	}

	return conditions
}

// JSON marshaling helpers

// MarshalTelemetryRule marshals TelemetryRule to JSON
func MarshalTelemetryRule(rule *TelemetryRule) ([]byte, error) {
	return json.Marshal(rule)
}

// UnmarshalTelemetryRule unmarshals JSON to TelemetryRule
func UnmarshalTelemetryRule(data []byte) (*TelemetryRule, error) {
	var rule TelemetryRule
	err := json.Unmarshal(data, &rule)
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// MarshalTelemetryProfile marshals TelemetryProfile to JSON
func MarshalTelemetryProfile(profile *TelemetryProfile) ([]byte, error) {
	return json.Marshal(profile)
}

// UnmarshalTelemetryProfile unmarshals JSON to TelemetryProfile
func UnmarshalTelemetryProfile(data []byte) (*TelemetryProfile, error) {
	var profile TelemetryProfile
	err := json.Unmarshal(data, &profile)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}
