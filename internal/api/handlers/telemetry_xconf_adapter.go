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

// XConfTelemetryClient adapter for v1 API
type XConfTelemetryClient struct {
	client *xconfadmin.Client
}

// NewXConfTelemetryClient creates a new v1 telemetry client adapter
func NewXConfTelemetryClient(client *xconfadmin.Client) *XConfTelemetryClient {
	return &XConfTelemetryClient{client: client}
}

func (c *XConfTelemetryClient) ListRules(ctx context.Context) ([]*domain.TelemetryRule, error) {
	return c.client.ListTelemetryRules(ctx)
}

func (c *XConfTelemetryClient) GetRule(ctx context.Context, ruleID string) (*domain.TelemetryRule, error) {
	return c.client.GetTelemetryRule(ctx, ruleID)
}

func (c *XConfTelemetryClient) CreateRule(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	return c.client.CreateTelemetryRule(ctx, rule)
}

func (c *XConfTelemetryClient) UpdateRule(ctx context.Context, ruleID string, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	return c.client.UpdateTelemetryRule(ctx, ruleID, rule)
}

func (c *XConfTelemetryClient) DeleteRule(ctx context.Context, ruleID string) error {
	return c.client.DeleteTelemetryRule(ctx, ruleID)
}

func (c *XConfTelemetryClient) ListProfiles(ctx context.Context) ([]*domain.TelemetryProfile, error) {
	return c.client.ListTelemetryProfiles(ctx)
}

func (c *XConfTelemetryClient) GetProfile(ctx context.Context, profileID string) (*domain.TelemetryProfile, error) {
	return c.client.GetTelemetryProfile(ctx, profileID)
}

func (c *XConfTelemetryClient) CreateProfile(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	return c.client.CreateTelemetryProfile(ctx, profile)
}

func (c *XConfTelemetryClient) UpdateProfile(ctx context.Context, profileID string, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	return c.client.UpdateTelemetryProfile(ctx, profileID, profile)
}

func (c *XConfTelemetryClient) DeleteProfile(ctx context.Context, profileID string) error {
	return c.client.DeleteTelemetryProfile(ctx, profileID)
}

// XConfTelemetryTwoClient adapter for v2 API
type XConfTelemetryTwoClient struct {
	client *xconfadmin.Client
}

// NewXConfTelemetryTwoClient creates a new v2 telemetry client adapter
func NewXConfTelemetryTwoClient(client *xconfadmin.Client) *XConfTelemetryTwoClient {
	return &XConfTelemetryTwoClient{client: client}
}

func (c *XConfTelemetryTwoClient) ListRules(ctx context.Context) ([]*domain.TelemetryRule, error) {
	return c.client.ListTelemetryTwoRules(ctx)
}

func (c *XConfTelemetryTwoClient) GetRule(ctx context.Context, ruleID string) (*domain.TelemetryRule, error) {
	return c.client.GetTelemetryTwoRule(ctx, ruleID)
}

func (c *XConfTelemetryTwoClient) CreateRule(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	return c.client.CreateTelemetryTwoRule(ctx, rule)
}

func (c *XConfTelemetryTwoClient) UpdateRule(ctx context.Context, ruleID string, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	return c.client.UpdateTelemetryTwoRule(ctx, ruleID, rule)
}

func (c *XConfTelemetryTwoClient) DeleteRule(ctx context.Context, ruleID string) error {
	return c.client.DeleteTelemetryTwoRule(ctx, ruleID)
}

func (c *XConfTelemetryTwoClient) ListProfiles(ctx context.Context) ([]*domain.TelemetryProfile, error) {
	return c.client.ListTelemetryTwoProfiles(ctx)
}

func (c *XConfTelemetryTwoClient) GetProfile(ctx context.Context, profileID string) (*domain.TelemetryProfile, error) {
	return c.client.GetTelemetryTwoProfile(ctx, profileID)
}

func (c *XConfTelemetryTwoClient) CreateProfile(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	return c.client.CreateTelemetryTwoProfile(ctx, profile)
}

func (c *XConfTelemetryTwoClient) UpdateProfile(ctx context.Context, profileID string, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	return c.client.UpdateTelemetryTwoProfile(ctx, profileID, profile)
}

func (c *XConfTelemetryTwoClient) DeleteProfile(ctx context.Context, profileID string) error {
	return c.client.DeleteTelemetryTwoProfile(ctx, profileID)
}
