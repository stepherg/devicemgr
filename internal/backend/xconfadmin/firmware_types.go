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

// XConfFirmwareConfig represents XConfAdmin's firmware configuration structure
type XConfFirmwareConfig struct {
	ID                string                 `json:"id"`
	Description       string                 `json:"description"`
	FirmwareFilename  string                 `json:"firmwareFilename"`
	FirmwareVersion   string                 `json:"firmwareVersion"`
	Model             string                 `json:"model"`
	SupportedModelIds []string               `json:"supportedModelIds,omitempty"`
	ApplicationType   string                 `json:"applicationType,omitempty"`
	Updated           int64                  `json:"updated,omitempty"`
	Properties        map[string]interface{} `json:"properties,omitempty"`
}

// XConfFirmwareRule represents XConfAdmin's firmware rule structure
type XConfFirmwareRule struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	Type             string                 `json:"type"`
	Active           bool                   `json:"active"`
	ApplicationType  string                 `json:"applicationType,omitempty"`
	Rule             map[string]interface{} `json:"rule,omitempty"`
	ApplicableAction map[string]interface{} `json:"applicableAction,omitempty"`
	Updated          int64                  `json:"updated,omitempty"`
}

// XConfFirmwareRuleTemplate represents XConfAdmin's firmware rule template structure
type XConfFirmwareRuleTemplate struct {
	ID               string                 `json:"id"`
	Priority         int                    `json:"priority"`
	Rule             map[string]interface{} `json:"rule,omitempty"`
	ApplicableAction map[string]interface{} `json:"applicableAction,omitempty"`
	Updated          int64                  `json:"updated,omitempty"`
}
