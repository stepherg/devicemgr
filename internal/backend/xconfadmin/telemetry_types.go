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

// XConfAdmin Telemetry V1 structures
// These mirror the structures from github.com/rdkcentral/xconfwebconfig

// TelemetryRule represents a telemetry rule in xconfadmin
type TelemetryRule struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	ApplicationType  string  `json:"applicationType"`
	BoundTelemetryID string  `json:"boundTelemetryId"`
	Negated          bool    `json:"negated,omitempty"`
	CompoundParts    []*Rule `json:"compoundParts,omitempty"`
	Updated          int64   `json:"updated,omitempty"`
}

// TelemetryProfile represents a telemetry profile in xconfadmin (v1)
type TelemetryProfile struct {
	ID               string             `json:"id"`
	Name             string             `json:"name"`
	TelemetryProfile []TelemetryElement `json:"telemetryProfile,omitempty"`
	Schedule         string             `json:"schedule,omitempty"`
	Expires          int64              `json:"expires,omitempty"`
	UploadRepository string             `json:"uploadRepository,omitempty"`
	UploadProtocol   string             `json:"uploadProtocol,omitempty"`
	ApplicationType  string             `json:"applicationType"`
}

// PermanentTelemetryProfile represents a permanent telemetry profile
type PermanentTelemetryProfile struct {
	ID               string             `json:"id"`
	Name             *string            `json:"telemetryProfile:name"` // XConf uses colonized field names
	TelemetryProfile []TelemetryElement `json:"telemetryProfile,omitempty"`
	Schedule         string             `json:"schedule,omitempty"`
	Expires          int64              `json:"expires,omitempty"`
	UploadRepository string             `json:"uploadRepository:URL,omitempty"`            // XConf uses colonized field names
	UploadProtocol   string             `json:"uploadRepository:uploadProtocol,omitempty"` // XConf uses colonized field names
	ApplicationType  string             `json:"applicationType"`
}

// TelemetryElement represents an element in a telemetry profile
type TelemetryElement struct {
	Header           string `json:"header,omitempty"`
	Content          string `json:"content,omitempty"`
	Type             string `json:"type,omitempty"`
	PollingFrequency string `json:"pollingFrequency,omitempty"`
	Component        string `json:"component,omitempty"`
}

// XConfAdmin Telemetry V2 structures

// TelemetryTwoRule represents a telemetry v2 rule in xconfadmin
type TelemetryTwoRule struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	ApplicationType   string     `json:"applicationType"`
	BoundTelemetryIDs []string   `json:"boundTelemetryIds,omitempty"`
	Negated           bool       `json:"negated,omitempty"`
	Condition         *Condition `json:"condition,omitempty"`
	CompoundParts     []*Rule    `json:"compoundParts,omitempty"`
	Updated           int64      `json:"updated,omitempty"`
}

// TelemetryTwoProfile represents a telemetry v2 profile
type TelemetryTwoProfile struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	ApplicationType string `json:"applicationType"`
	JsonConfig      string `json:"jsonconfig"` // XConf v2 stores the profile as a JSON string
	Updated         int64  `json:"updated,omitempty"`
}

// TelemetryTwoElement represents an element in a telemetry v2 profile
type TelemetryTwoElement struct {
	Header           string `json:"header,omitempty"`
	Content          string `json:"content,omitempty"`
	Type             string `json:"type,omitempty"`
	PollingFrequency string `json:"pollingFrequency,omitempty"`
	Component        string `json:"component,omitempty"`
}

// Rule represents a rules engine rule
type Rule struct {
	Condition     *Condition `json:"condition,omitempty"`
	CompoundParts []*Rule    `json:"compoundParts,omitempty"`
	Relation      string     `json:"relation,omitempty"`
	Negated       bool       `json:"negated,omitempty"`
}

// Condition represents a rule condition
type Condition struct {
	FreeArg   *FreeArg  `json:"freeArg,omitempty"`
	FixedArg  *FixedArg `json:"fixedArg,omitempty"`
	Operation string    `json:"operation,omitempty"`
}

// FreeArg represents a free argument in a condition
type FreeArg struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

// FixedArg represents a fixed argument in a condition
type FixedArg struct {
	Bean *FixedArgBean `json:"bean"`
}

// FixedArgBean represents the bean containing the value
type FixedArgBean struct {
	Value interface{} `json:"value"`
}

// TimestampedRule represents a temporary rule with timestamp
type TimestampedRule struct {
	Rule      Rule  `json:"rule"`
	Timestamp int64 `json:"timestamp"`
}

// PermanentTelemetryRuleDescriptor describes a permanent telemetry rule
type PermanentTelemetryRuleDescriptor struct {
	RuleId   string `json:"ruleId"`
	RuleName string `json:"ruleName"`
}

// TelemetryProfileDescriptor describes a telemetry profile
type TelemetryProfileDescriptor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
