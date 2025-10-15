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
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/stepherg/devicemgr/internal/domain"
)

const (
	firmwareConfigPath       = "/xconfAdminService/firmwareconfig"
	firmwareRulePath         = "/xconfAdminService/firmwarerule"
	firmwareRuleTemplatePath = "/xconfAdminService/firmwareruletemplate"
)

// ========== Firmware Config Methods ==========

// ListFirmwareConfigs retrieves all firmware configs from XConfAdmin
func (c *Client) ListFirmwareConfigs(ctx context.Context) ([]*domain.FirmwareConfig, error) {
	resp, err := c.baseClient.Get(ctx, firmwareConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to list firmware configs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfConfigs []*XConfFirmwareConfig
	if err := json.NewDecoder(resp.Body).Decode(&xconfConfigs); err != nil {
		return nil, fmt.Errorf("failed to decode firmware configs response: %w", err)
	}

	return XConfFirmwareConfigsListToDomain(xconfConfigs), nil
}

// CreateFirmwareConfig creates a new firmware config in XConfAdmin
func (c *Client) CreateFirmwareConfig(ctx context.Context, config *domain.FirmwareConfig) error {
	if config == nil {
		return fmt.Errorf("firmware config cannot be nil")
	}

	xconfConfig := DomainFirmwareConfigToXConf(config)

	// Debug logging
	if debugPayload, err := json.MarshalIndent(xconfConfig, "", "  "); err == nil {
		c.logger.Debug("Creating firmware config", "full_payload", string(debugPayload))
	}

	resp, err := c.baseClient.Post(ctx, firmwareConfigPath, xconfConfig)
	if err != nil {
		return fmt.Errorf("failed to create firmware config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		responseBody, _ := io.ReadAll(resp.Body)
		c.logger.Error("Failed to create firmware config", "status", resp.StatusCode, "error", string(responseBody))
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// UpdateFirmwareConfig updates an existing firmware config in XConfAdmin
func (c *Client) UpdateFirmwareConfig(ctx context.Context, config *domain.FirmwareConfig) error {
	if config == nil {
		return fmt.Errorf("firmware config cannot be nil")
	}

	xconfConfig := DomainFirmwareConfigToXConf(config)

	resp, err := c.baseClient.Put(ctx, firmwareConfigPath, xconfConfig)
	if err != nil {
		return fmt.Errorf("failed to update firmware config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// DeleteFirmwareConfig deletes a firmware config from XConfAdmin
func (c *Client) DeleteFirmwareConfig(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("firmware config ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", firmwareConfigPath, id)
	resp, err := c.baseClient.Delete(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to delete firmware config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetFirmwareConfig retrieves a specific firmware config from XConfAdmin
func (c *Client) GetFirmwareConfig(ctx context.Context, id string) (*domain.FirmwareConfig, error) {
	if id == "" {
		return nil, fmt.Errorf("firmware config ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", firmwareConfigPath, id)
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to get firmware config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("firmware config not found: %s", id)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfConfig XConfFirmwareConfig
	if err := json.NewDecoder(resp.Body).Decode(&xconfConfig); err != nil {
		return nil, fmt.Errorf("failed to decode firmware config response: %w", err)
	}

	return XConfFirmwareConfigToDomain(&xconfConfig), nil
}

// GetFirmwareConfigsByModel retrieves firmware configs for a specific model
func (c *Client) GetFirmwareConfigsByModel(ctx context.Context, modelID string) ([]*domain.FirmwareConfig, error) {
	if modelID == "" {
		return nil, fmt.Errorf("model ID cannot be empty")
	}

	url := fmt.Sprintf("%s/model/%s", firmwareConfigPath, modelID)
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to get firmware configs by model: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfConfigs []*XConfFirmwareConfig
	if err := json.NewDecoder(resp.Body).Decode(&xconfConfigs); err != nil {
		return nil, fmt.Errorf("failed to decode firmware configs response: %w", err)
	}

	return XConfFirmwareConfigsListToDomain(xconfConfigs), nil
}

// FilterFirmwareConfigs retrieves firmware configs matching filter criteria
func (c *Client) FilterFirmwareConfigs(ctx context.Context, filter map[string]interface{}) ([]*domain.FirmwareConfig, error) {
	url := fmt.Sprintf("%s/filtered", firmwareConfigPath)

	resp, err := c.baseClient.Post(ctx, url, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to filter firmware configs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfConfigs []*XConfFirmwareConfig
	if err := json.NewDecoder(resp.Body).Decode(&xconfConfigs); err != nil {
		return nil, fmt.Errorf("failed to decode filtered firmware configs response: %w", err)
	}

	return XConfFirmwareConfigsListToDomain(xconfConfigs), nil
}

// BulkCreateFirmwareConfigs creates multiple firmware configs
func (c *Client) BulkCreateFirmwareConfigs(ctx context.Context, configs []*domain.FirmwareConfig) error {
	if len(configs) == 0 {
		return fmt.Errorf("configs list cannot be empty")
	}

	xconfConfigs := make([]*XConfFirmwareConfig, 0, len(configs))
	for _, config := range configs {
		xconfConfigs = append(xconfConfigs, DomainFirmwareConfigToXConf(config))
	}

	url := fmt.Sprintf("%s/entities", firmwareConfigPath)
	resp, err := c.baseClient.Post(ctx, url, xconfConfigs)
	if err != nil {
		return fmt.Errorf("failed to bulk create firmware configs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// BulkUpdateFirmwareConfigs updates multiple firmware configs
func (c *Client) BulkUpdateFirmwareConfigs(ctx context.Context, configs []*domain.FirmwareConfig) error {
	if len(configs) == 0 {
		return fmt.Errorf("configs list cannot be empty")
	}

	xconfConfigs := make([]*XConfFirmwareConfig, 0, len(configs))
	for _, config := range configs {
		xconfConfigs = append(xconfConfigs, DomainFirmwareConfigToXConf(config))
	}

	url := fmt.Sprintf("%s/entities", firmwareConfigPath)
	resp, err := c.baseClient.Put(ctx, url, xconfConfigs)
	if err != nil {
		return fmt.Errorf("failed to bulk update firmware configs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// ========== Firmware Rule Methods ==========

// ListFirmwareRules retrieves all firmware rules from XConfAdmin
func (c *Client) ListFirmwareRules(ctx context.Context) ([]*domain.FirmwareRule, error) {
	resp, err := c.baseClient.Get(ctx, firmwareRulePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list firmware rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRules []*XConfFirmwareRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRules); err != nil {
		return nil, fmt.Errorf("failed to decode firmware rules response: %w", err)
	}

	return XConfFirmwareRulesListToDomain(xconfRules), nil
}

// CreateFirmwareRule creates a new firmware rule in XConfAdmin
func (c *Client) CreateFirmwareRule(ctx context.Context, rule *domain.FirmwareRule) error {
	if rule == nil {
		return fmt.Errorf("firmware rule cannot be nil")
	}

	xconfRule := DomainFirmwareRuleToXConf(rule)

	// Debug logging
	if debugPayload, err := json.MarshalIndent(xconfRule, "", "  "); err == nil {
		c.logger.Debug("Creating firmware rule", "full_payload", string(debugPayload))
	}

	resp, err := c.baseClient.Post(ctx, firmwareRulePath, xconfRule)
	if err != nil {
		return fmt.Errorf("failed to create firmware rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		responseBody, _ := io.ReadAll(resp.Body)
		c.logger.Error("Failed to create firmware rule", "status", resp.StatusCode, "error", string(responseBody))
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// UpdateFirmwareRule updates an existing firmware rule in XConfAdmin
func (c *Client) UpdateFirmwareRule(ctx context.Context, rule *domain.FirmwareRule) error {
	if rule == nil {
		return fmt.Errorf("firmware rule cannot be nil")
	}

	xconfRule := DomainFirmwareRuleToXConf(rule)

	resp, err := c.baseClient.Put(ctx, firmwareRulePath, xconfRule)
	if err != nil {
		return fmt.Errorf("failed to update firmware rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// DeleteFirmwareRule deletes a firmware rule from XConfAdmin
func (c *Client) DeleteFirmwareRule(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("firmware rule ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", firmwareRulePath, id)
	resp, err := c.baseClient.Delete(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to delete firmware rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetFirmwareRule retrieves a specific firmware rule from XConfAdmin
func (c *Client) GetFirmwareRule(ctx context.Context, id string) (*domain.FirmwareRule, error) {
	if id == "" {
		return nil, fmt.Errorf("firmware rule ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", firmwareRulePath, id)
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to get firmware rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("firmware rule not found: %s", id)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRule XConfFirmwareRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRule); err != nil {
		return nil, fmt.Errorf("failed to decode firmware rule response: %w", err)
	}

	return XConfFirmwareRuleToDomain(&xconfRule), nil
}

// FilterFirmwareRules retrieves firmware rules matching filter criteria
func (c *Client) FilterFirmwareRules(ctx context.Context, filter map[string]interface{}) ([]*domain.FirmwareRule, error) {
	url := fmt.Sprintf("%s/filtered", firmwareRulePath)

	resp, err := c.baseClient.Post(ctx, url, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to filter firmware rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRules []*XConfFirmwareRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRules); err != nil {
		return nil, fmt.Errorf("failed to decode filtered firmware rules response: %w", err)
	}

	return XConfFirmwareRulesListToDomain(xconfRules), nil
}

// BulkCreateFirmwareRules creates multiple firmware rules
func (c *Client) BulkCreateFirmwareRules(ctx context.Context, rules []*domain.FirmwareRule) error {
	if len(rules) == 0 {
		return fmt.Errorf("rules list cannot be empty")
	}

	xconfRules := make([]*XConfFirmwareRule, 0, len(rules))
	for _, rule := range rules {
		xconfRules = append(xconfRules, DomainFirmwareRuleToXConf(rule))
	}

	url := fmt.Sprintf("%s/entities", firmwareRulePath)
	resp, err := c.baseClient.Post(ctx, url, xconfRules)
	if err != nil {
		return fmt.Errorf("failed to bulk create firmware rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// BulkUpdateFirmwareRules updates multiple firmware rules
func (c *Client) BulkUpdateFirmwareRules(ctx context.Context, rules []*domain.FirmwareRule) error {
	if len(rules) == 0 {
		return fmt.Errorf("rules list cannot be empty")
	}

	xconfRules := make([]*XConfFirmwareRule, 0, len(rules))
	for _, rule := range rules {
		xconfRules = append(xconfRules, DomainFirmwareRuleToXConf(rule))
	}

	url := fmt.Sprintf("%s/entities", firmwareRulePath)
	resp, err := c.baseClient.Put(ctx, url, xconfRules)
	if err != nil {
		return fmt.Errorf("failed to bulk update firmware rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// ========== Firmware Rule Template Methods ==========

// ListFirmwareRuleTemplates retrieves all firmware rule templates from XConfAdmin
func (c *Client) ListFirmwareRuleTemplates(ctx context.Context) ([]*domain.FirmwareRuleTemplate, error) {
	resp, err := c.baseClient.Get(ctx, firmwareRuleTemplatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list firmware rule templates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfTemplates []*XConfFirmwareRuleTemplate
	if err := json.NewDecoder(resp.Body).Decode(&xconfTemplates); err != nil {
		return nil, fmt.Errorf("failed to decode firmware rule templates response: %w", err)
	}

	return XConfFirmwareRuleTemplatesListToDomain(xconfTemplates), nil
}

// CreateFirmwareRuleTemplate creates a new firmware rule template in XConfAdmin
func (c *Client) CreateFirmwareRuleTemplate(ctx context.Context, template *domain.FirmwareRuleTemplate) error {
	if template == nil {
		return fmt.Errorf("firmware rule template cannot be nil")
	}

	xconfTemplate := DomainFirmwareRuleTemplateToXConf(template)

	// Debug logging
	if payload, err := json.MarshalIndent(xconfTemplate, "", "  "); err == nil {
		c.logger.Debug("Creating firmware rule template", "full_payload", string(payload))
	}

	resp, err := c.baseClient.Post(ctx, firmwareRuleTemplatePath, xconfTemplate)
	if err != nil {
		return fmt.Errorf("failed to create firmware rule template: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// UpdateFirmwareRuleTemplate updates an existing firmware rule template in XConfAdmin
func (c *Client) UpdateFirmwareRuleTemplate(ctx context.Context, template *domain.FirmwareRuleTemplate) error {
	if template == nil {
		return fmt.Errorf("firmware rule template cannot be nil")
	}

	xconfTemplate := DomainFirmwareRuleTemplateToXConf(template)

	resp, err := c.baseClient.Put(ctx, firmwareRuleTemplatePath, xconfTemplate)
	if err != nil {
		return fmt.Errorf("failed to update firmware rule template: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// DeleteFirmwareRuleTemplate deletes a firmware rule template from XConfAdmin
func (c *Client) DeleteFirmwareRuleTemplate(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("firmware rule template ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", firmwareRuleTemplatePath, id)
	resp, err := c.baseClient.Delete(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to delete firmware rule template: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetFirmwareRuleTemplate retrieves a specific firmware rule template from XConfAdmin
func (c *Client) GetFirmwareRuleTemplate(ctx context.Context, id string) (*domain.FirmwareRuleTemplate, error) {
	if id == "" {
		return nil, fmt.Errorf("firmware rule template ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", firmwareRuleTemplatePath, id)
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to get firmware rule template: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("firmware rule template not found: %s", id)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfTemplate XConfFirmwareRuleTemplate
	if err := json.NewDecoder(resp.Body).Decode(&xconfTemplate); err != nil {
		return nil, fmt.Errorf("failed to decode firmware rule template response: %w", err)
	}

	return XConfFirmwareRuleTemplateToDomain(&xconfTemplate), nil
}

// ExportFirmwareRuleTemplate exports a firmware rule template
func (c *Client) ExportFirmwareRuleTemplate(ctx context.Context, id string) ([]byte, error) {
	if id == "" {
		return nil, fmt.Errorf("firmware rule template ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s/export", firmwareRuleTemplatePath, id)
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to export firmware rule template: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

// ExportAllFirmwareRuleTemplates exports all firmware rule templates
func (c *Client) ExportAllFirmwareRuleTemplates(ctx context.Context) ([]byte, error) {
	url := fmt.Sprintf("%s/export", firmwareRuleTemplatePath)
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to export all firmware rule templates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

// ImportFirmwareRuleTemplate imports a firmware rule template
func (c *Client) ImportFirmwareRuleTemplate(ctx context.Context, data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("import data cannot be empty")
	}

	url := fmt.Sprintf("%s/import", firmwareRuleTemplatePath)
	resp, err := c.baseClient.Post(ctx, url, data)
	if err != nil {
		return fmt.Errorf("failed to import firmware rule template: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
