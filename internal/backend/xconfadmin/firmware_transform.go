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
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
)

// DomainFirmwareConfigToXConf converts domain FirmwareConfig to XConfAdmin structure
func DomainFirmwareConfigToXConf(config *domain.FirmwareConfig) *XConfFirmwareConfig {
	if config == nil {
		return nil
	}

	// XConf requires firmwareFilename field - use version as filename if not in properties
	firmwareFilename := config.FirmwareVersion
	if filename, ok := config.Properties["firmwareFilename"].(string); ok && filename != "" {
		firmwareFilename = filename
	}

	xconfConfig := &XConfFirmwareConfig{
		ID:                config.ID,
		Description:       config.Description,
		FirmwareFilename:  firmwareFilename,
		FirmwareVersion:   config.FirmwareVersion,
		Model:             config.Model,
		SupportedModelIds: config.SupportedModels,
		ApplicationType:   config.ApplicationType,
		Properties:        config.Properties,
	}

	if !config.UpdatedAt.IsZero() {
		xconfConfig.Updated = config.UpdatedAt.UnixMilli()
	}

	return xconfConfig
}

// XConfFirmwareConfigToDomain converts XConfAdmin FirmwareConfig to domain structure
func XConfFirmwareConfigToDomain(xconfConfig *XConfFirmwareConfig) *domain.FirmwareConfig {
	if xconfConfig == nil {
		return nil
	}

	config := &domain.FirmwareConfig{
		ID:              xconfConfig.ID,
		Description:     xconfConfig.Description,
		FirmwareVersion: xconfConfig.FirmwareVersion,
		Model:           xconfConfig.Model,
		SupportedModels: xconfConfig.SupportedModelIds,
		ApplicationType: xconfConfig.ApplicationType,
		Properties:      xconfConfig.Properties,
	}

	if xconfConfig.Updated > 0 {
		config.UpdatedAt = time.UnixMilli(xconfConfig.Updated)
	}

	return config
}

// XConfFirmwareConfigsListToDomain converts a list of XConfAdmin firmware configs to domain configs
func XConfFirmwareConfigsListToDomain(xconfConfigs []*XConfFirmwareConfig) []*domain.FirmwareConfig {
	if xconfConfigs == nil {
		return nil
	}

	configs := make([]*domain.FirmwareConfig, 0, len(xconfConfigs))
	for _, xconfConfig := range xconfConfigs {
		if config := XConfFirmwareConfigToDomain(xconfConfig); config != nil {
			configs = append(configs, config)
		}
	}

	return configs
}

// DomainFirmwareRuleToXConf converts domain FirmwareRule to XConfAdmin structure
func DomainFirmwareRuleToXConf(rule *domain.FirmwareRule) *XConfFirmwareRule {
	if rule == nil {
		return nil
	}

	// XConf requires applicationType - default to "stb" if not specified
	applicationType := "stb"
	if rule.Rule != nil {
		if appType, ok := rule.Rule["applicationType"].(string); ok && appType != "" {
			applicationType = appType
		}
	}

	xconfRule := &XConfFirmwareRule{
		ID:               rule.ID,
		Name:             rule.Name,
		Type:             rule.Type,
		Active:           rule.Active,
		ApplicationType:  applicationType,
		Rule:             rule.Rule,
		ApplicableAction: rule.ApplicableAction,
	}

	if !rule.UpdatedAt.IsZero() {
		xconfRule.Updated = rule.UpdatedAt.UnixMilli()
	}

	return xconfRule
}

// XConfFirmwareRuleToDomain converts XConfAdmin FirmwareRule to domain structure
func XConfFirmwareRuleToDomain(xconfRule *XConfFirmwareRule) *domain.FirmwareRule {
	if xconfRule == nil {
		return nil
	}

	rule := &domain.FirmwareRule{
		ID:               xconfRule.ID,
		Name:             xconfRule.Name,
		Type:             xconfRule.Type,
		Active:           xconfRule.Active,
		Rule:             xconfRule.Rule,
		ApplicableAction: xconfRule.ApplicableAction,
	}

	if xconfRule.Updated > 0 {
		rule.UpdatedAt = time.UnixMilli(xconfRule.Updated)
	}

	return rule
}

// XConfFirmwareRulesListToDomain converts a list of XConfAdmin firmware rules to domain rules
func XConfFirmwareRulesListToDomain(xconfRules []*XConfFirmwareRule) []*domain.FirmwareRule {
	if xconfRules == nil {
		return nil
	}

	rules := make([]*domain.FirmwareRule, 0, len(xconfRules))
	for _, xconfRule := range xconfRules {
		if rule := XConfFirmwareRuleToDomain(xconfRule); rule != nil {
			rules = append(rules, rule)
		}
	}

	return rules
}

// DomainFirmwareRuleTemplateToXConf converts domain FirmwareRuleTemplate to XConfAdmin structure
func DomainFirmwareRuleTemplateToXConf(template *domain.FirmwareRuleTemplate) *XConfFirmwareRuleTemplate {
	if template == nil {
		return nil
	}

	xconfTemplate := &XConfFirmwareRuleTemplate{
		ID:               template.ID,
		Priority:         template.Priority,
		Rule:             template.Rule,
		ApplicableAction: template.ApplicableAction,
	}

	if !template.UpdatedAt.IsZero() {
		xconfTemplate.Updated = template.UpdatedAt.UnixMilli()
	}

	return xconfTemplate
}

// XConfFirmwareRuleTemplateToDomain converts XConfAdmin FirmwareRuleTemplate to domain structure
func XConfFirmwareRuleTemplateToDomain(xconfTemplate *XConfFirmwareRuleTemplate) *domain.FirmwareRuleTemplate {
	if xconfTemplate == nil {
		return nil
	}

	template := &domain.FirmwareRuleTemplate{
		ID:               xconfTemplate.ID,
		Priority:         xconfTemplate.Priority,
		Rule:             xconfTemplate.Rule,
		ApplicableAction: xconfTemplate.ApplicableAction,
	}

	if xconfTemplate.Updated > 0 {
		template.UpdatedAt = time.UnixMilli(xconfTemplate.Updated)
	}

	return template
}

// XConfFirmwareRuleTemplatesListToDomain converts a list of XConfAdmin firmware rule templates to domain templates
func XConfFirmwareRuleTemplatesListToDomain(xconfTemplates []*XConfFirmwareRuleTemplate) []*domain.FirmwareRuleTemplate {
	if xconfTemplates == nil {
		return nil
	}

	templates := make([]*domain.FirmwareRuleTemplate, 0, len(xconfTemplates))
	for _, xconfTemplate := range xconfTemplates {
		if template := XConfFirmwareRuleTemplateToDomain(xconfTemplate); template != nil {
			templates = append(templates, template)
		}
	}

	return templates
}
