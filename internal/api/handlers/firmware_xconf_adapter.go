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
package handlers

import (
	"context"

	"github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/domain"
)

// XConfFirmwareClient adapter for Firmware operations
type XConfFirmwareClient struct {
	client *xconfadmin.Client
}

// NewXConfFirmwareClient creates a new firmware client adapter
func NewXConfFirmwareClient(client *xconfadmin.Client) *XConfFirmwareClient {
	return &XConfFirmwareClient{client: client}
}

// Firmware Config methods

func (c *XConfFirmwareClient) ListFirmwareConfigs(ctx context.Context) ([]*domain.FirmwareConfig, error) {
	return c.client.ListFirmwareConfigs(ctx)
}

func (c *XConfFirmwareClient) GetFirmwareConfig(ctx context.Context, id string) (*domain.FirmwareConfig, error) {
	return c.client.GetFirmwareConfig(ctx, id)
}

func (c *XConfFirmwareClient) CreateFirmwareConfig(ctx context.Context, config *domain.FirmwareConfig) error {
	return c.client.CreateFirmwareConfig(ctx, config)
}

func (c *XConfFirmwareClient) UpdateFirmwareConfig(ctx context.Context, config *domain.FirmwareConfig) error {
	return c.client.UpdateFirmwareConfig(ctx, config)
}

func (c *XConfFirmwareClient) DeleteFirmwareConfig(ctx context.Context, id string) error {
	return c.client.DeleteFirmwareConfig(ctx, id)
}

func (c *XConfFirmwareClient) GetFirmwareConfigsByModel(ctx context.Context, modelID string) ([]*domain.FirmwareConfig, error) {
	return c.client.GetFirmwareConfigsByModel(ctx, modelID)
}

func (c *XConfFirmwareClient) FilterFirmwareConfigs(ctx context.Context, filter map[string]interface{}) ([]*domain.FirmwareConfig, error) {
	return c.client.FilterFirmwareConfigs(ctx, filter)
}

func (c *XConfFirmwareClient) BulkCreateFirmwareConfigs(ctx context.Context, configs []*domain.FirmwareConfig) error {
	return c.client.BulkCreateFirmwareConfigs(ctx, configs)
}

func (c *XConfFirmwareClient) BulkUpdateFirmwareConfigs(ctx context.Context, configs []*domain.FirmwareConfig) error {
	return c.client.BulkUpdateFirmwareConfigs(ctx, configs)
}

// Firmware Rule methods

func (c *XConfFirmwareClient) ListFirmwareRules(ctx context.Context) ([]*domain.FirmwareRule, error) {
	return c.client.ListFirmwareRules(ctx)
}

func (c *XConfFirmwareClient) GetFirmwareRule(ctx context.Context, id string) (*domain.FirmwareRule, error) {
	return c.client.GetFirmwareRule(ctx, id)
}

func (c *XConfFirmwareClient) CreateFirmwareRule(ctx context.Context, rule *domain.FirmwareRule) error {
	return c.client.CreateFirmwareRule(ctx, rule)
}

func (c *XConfFirmwareClient) UpdateFirmwareRule(ctx context.Context, rule *domain.FirmwareRule) error {
	return c.client.UpdateFirmwareRule(ctx, rule)
}

func (c *XConfFirmwareClient) DeleteFirmwareRule(ctx context.Context, id string) error {
	return c.client.DeleteFirmwareRule(ctx, id)
}

func (c *XConfFirmwareClient) FilterFirmwareRules(ctx context.Context, filter map[string]interface{}) ([]*domain.FirmwareRule, error) {
	return c.client.FilterFirmwareRules(ctx, filter)
}

func (c *XConfFirmwareClient) BulkCreateFirmwareRules(ctx context.Context, rules []*domain.FirmwareRule) error {
	return c.client.BulkCreateFirmwareRules(ctx, rules)
}

func (c *XConfFirmwareClient) BulkUpdateFirmwareRules(ctx context.Context, rules []*domain.FirmwareRule) error {
	return c.client.BulkUpdateFirmwareRules(ctx, rules)
}

// Firmware Rule Template methods

func (c *XConfFirmwareClient) ListFirmwareRuleTemplates(ctx context.Context) ([]*domain.FirmwareRuleTemplate, error) {
	return c.client.ListFirmwareRuleTemplates(ctx)
}

func (c *XConfFirmwareClient) GetFirmwareRuleTemplate(ctx context.Context, id string) (*domain.FirmwareRuleTemplate, error) {
	return c.client.GetFirmwareRuleTemplate(ctx, id)
}

func (c *XConfFirmwareClient) CreateFirmwareRuleTemplate(ctx context.Context, template *domain.FirmwareRuleTemplate) error {
	return c.client.CreateFirmwareRuleTemplate(ctx, template)
}

func (c *XConfFirmwareClient) UpdateFirmwareRuleTemplate(ctx context.Context, template *domain.FirmwareRuleTemplate) error {
	return c.client.UpdateFirmwareRuleTemplate(ctx, template)
}

func (c *XConfFirmwareClient) DeleteFirmwareRuleTemplate(ctx context.Context, id string) error {
	return c.client.DeleteFirmwareRuleTemplate(ctx, id)
}

func (c *XConfFirmwareClient) ExportFirmwareRuleTemplate(ctx context.Context, id string) ([]byte, error) {
	return c.client.ExportFirmwareRuleTemplate(ctx, id)
}

func (c *XConfFirmwareClient) ExportAllFirmwareRuleTemplates(ctx context.Context) ([]byte, error) {
	return c.client.ExportAllFirmwareRuleTemplates(ctx)
}

func (c *XConfFirmwareClient) ImportFirmwareRuleTemplate(ctx context.Context, data []byte) error {
	return c.client.ImportFirmwareRuleTemplate(ctx, data)
}
