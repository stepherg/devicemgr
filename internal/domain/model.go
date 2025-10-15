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
package domain

import "time"

// Model represents a device model in the system
type Model struct {
	// ID is the unique model identifier
	ID string `json:"id"`

	// Description provides details about the model
	Description string `json:"description"`

	// UpdatedAt is when the model was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// Environment represents a deployment environment for devices
type Environment struct {
	// ID is the unique environment identifier
	ID string `json:"id"`

	// Description provides details about the environment
	Description string `json:"description"`

	// UpdatedAt is when the environment was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// FirmwareConfig represents a firmware configuration entry
type FirmwareConfig struct {
	// ID is the unique configuration identifier
	ID string `json:"id"`

	// Description provides details about this firmware config
	Description string `json:"description"`

	// FirmwareVersion is the version identifier for this firmware
	FirmwareVersion string `json:"firmware_version"`

	// Model is the device model this firmware applies to
	Model string `json:"model"`

	// SupportedModels lists all models this firmware supports
	SupportedModels []string `json:"supported_models,omitempty"`

	// ApplicationType identifies the application (e.g., "stb", "xhome")
	ApplicationType string `json:"application_type,omitempty"`

	// Properties contains additional metadata
	Properties map[string]interface{} `json:"properties,omitempty"`

	// UpdatedAt is when this configuration was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// FirmwareRule represents a rule for firmware distribution
type FirmwareRule struct {
	// ID is the unique rule identifier
	ID string `json:"id"`

	// Name is a human-readable name for the rule
	Name string `json:"name"`

	// Type identifies the rule type
	Type string `json:"type"`

	// Active indicates if the rule is currently active
	Active bool `json:"active"`

	// Rule contains the rule definition
	Rule map[string]interface{} `json:"rule,omitempty"`

	// ApplicableAction defines the action to take when rule matches
	ApplicableAction map[string]interface{} `json:"applicable_action,omitempty"`

	// UpdatedAt is when the rule was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// FirmwareRuleTemplate represents a reusable firmware rule template
type FirmwareRuleTemplate struct {
	// ID is the unique template identifier
	ID string `json:"id"`

	// Priority determines evaluation order
	Priority int `json:"priority"`

	// Rule contains the rule definition
	Rule map[string]interface{} `json:"rule,omitempty"`

	// ApplicableAction defines the action to take when rule matches
	ApplicableAction map[string]interface{} `json:"applicable_action,omitempty"`

	// UpdatedAt is when the template was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// DCMFormula represents a Device Configuration Management formula
type DCMFormula struct {
	// ID is the unique formula identifier
	ID string `json:"id"`

	// Name is a human-readable name for the formula
	Name string `json:"name"`

	// Description provides details about this formula
	Description string `json:"description,omitempty"`

	// Priority determines evaluation order
	Priority int `json:"priority"`

	// Percentage determines sample rate for this formula
	Percentage int `json:"percentage"`

	// RuleExpression contains the conditional logic
	RuleExpression string `json:"rule_expression,omitempty"`

	// Condition contains the rule condition (structured)
	Condition map[string]interface{} `json:"condition,omitempty"`

	// CompoundParts contains compound rule parts
	CompoundParts []interface{} `json:"compound_parts,omitempty"`

	// Negated indicates if the rule is negated
	Negated bool `json:"negated,omitempty"`

	// DeviceSettings lists associated device settings IDs
	DeviceSettings []string `json:"device_settings,omitempty"`

	// LogUploadSettings lists associated log upload settings IDs
	LogUploadSettings []string `json:"log_upload_settings,omitempty"`

	// UploadRepository references the upload repository
	UploadRepository *UploadRepositoryRef `json:"upload_repository,omitempty"`

	// EnvCondition contains environment-based conditions
	EnvCondition map[string]interface{} `json:"env_condition,omitempty"`

	// UpdatedAt is when the formula was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// UploadRepositoryRef is a reference to an upload repository
type UploadRepositoryRef struct {
	// ID is the unique repository identifier
	ID string `json:"id"`

	// Name is the repository name
	Name string `json:"name,omitempty"`
}

// LogUploadSettings represents configuration for device log uploads
type LogUploadSettings struct {
	// ID is the unique settings identifier
	ID string `json:"id"`

	// Name is a human-readable name
	Name string `json:"name"`

	// UploadSchedule defines when logs should be uploaded
	UploadSchedule *UploadSchedule `json:"upload_schedule,omitempty"`

	// UploadRepository references where logs should be uploaded
	UploadRepository *UploadRepositoryRef `json:"upload_repository,omitempty"`

	// LogFiles lists the log files to upload
	LogFiles []string `json:"log_files,omitempty"`

	// ModeToGetLogFiles defines how to retrieve log files
	ModeToGetLogFiles string `json:"mode_to_get_log_files,omitempty"`

	// Properties contains additional metadata
	Properties map[string]interface{} `json:"properties,omitempty"`

	// UpdatedAt is when the settings were last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// UploadSchedule represents the schedule configuration for log uploads
type UploadSchedule struct {
	// Type identifies the schedule type (e.g., "cron", "interval")
	Type string `json:"type"`

	// Expression contains the schedule expression
	Expression string `json:"expression"`

	// TimeWindowMinutes defines the upload window duration
	TimeWindowMinutes int `json:"time_window_minutes,omitempty"`

	// StartTime defines when uploads can begin
	StartTime string `json:"start_time,omitempty"`

	// EndTime defines when uploads must complete
	EndTime string `json:"end_time,omitempty"`
}

// UploadRepository represents a destination for device uploads
type UploadRepository struct {
	// ID is the unique repository identifier
	ID string `json:"id"`

	// Name is a human-readable name
	Name string `json:"name"`

	// Description provides details about this repository
	Description string `json:"description,omitempty"`

	// URL is the repository endpoint
	URL string `json:"url"`

	// Protocol identifies the upload protocol (e.g., "HTTP", "TFTP")
	Protocol string `json:"protocol"`

	// Properties contains additional metadata
	Properties map[string]interface{} `json:"properties,omitempty"`

	// UpdatedAt is when the repository was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// DeviceSettings represents configuration settings for devices
type DeviceSettings struct {
	// ID is the unique settings identifier
	ID string `json:"id"`

	// Name is a human-readable name
	Name string `json:"name"`

	// Description provides details about these settings
	Description string `json:"description,omitempty"`

	// CheckOnReboot indicates if settings should be checked on device reboot
	CheckOnReboot bool `json:"check_on_reboot"`

	// SettingType identifies the type of settings
	SettingType string `json:"setting_type"`

	// SettingProfiles contains the configuration profiles
	SettingProfiles []SettingProfile `json:"setting_profiles,omitempty"`

	// Properties contains additional metadata
	Properties map[string]interface{} `json:"properties,omitempty"`

	// UpdatedAt is when the settings were last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// SettingProfile represents a configuration profile within device settings
type SettingProfile struct {
	// SettingProfileID is the unique profile identifier
	SettingProfileID string `json:"setting_profile_id"`

	// SettingType identifies the type of settings in this profile
	SettingType string `json:"setting_type"`

	// Properties contains the profile configuration
	Properties map[string]interface{} `json:"properties,omitempty"`
}

// RFCFeature represents a Remote Feature Control feature
type RFCFeature struct {
	// ID is the unique feature identifier
	ID string `json:"id"`

	// Name is a human-readable name for the feature
	Name string `json:"name"`

	// FeatureName identifies the feature instance
	FeatureName string `json:"featureName"`

	// EffectiveImmediate indicates if the feature takes effect immediately
	EffectiveImmediate bool `json:"effectiveImmediate"`

	// Enable indicates if the feature is enabled
	Enable bool `json:"enable"`

	// ConfigData contains feature configuration parameters (properties in API)
	ConfigData map[string]interface{} `json:"configData,omitempty"`

	// ApplicationType identifies the application (e.g., "stb", "xhome")
	ApplicationType string `json:"applicationType,omitempty"`

	// UpdatedAt is when the feature was last modified
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// RFCFeatureRule represents a rule for RFC feature assignment
type RFCFeatureRule struct {
	// ID is the unique rule identifier
	ID string `json:"id"`

	// Name is a human-readable name for the rule
	Name string `json:"name"`

	// Priority determines evaluation order
	Priority int `json:"priority"`

	// Rule contains the rule definition
	Rule map[string]interface{} `json:"rule,omitempty"`

	// FeatureIDs lists the RFC features assigned by this rule
	FeatureIDs []string `json:"featureIds,omitempty"` // XConf uses "featureIds"

	// ApplicationType identifies the application (e.g., "stb", "xhome")
	ApplicationType string `json:"applicationType,omitempty"`

	// UpdatedAt is when the rule was last modified
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}
