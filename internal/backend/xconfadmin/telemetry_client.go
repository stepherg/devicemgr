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
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
)

const (
	telemetryV1RulePath    = "/xconfAdminService/telemetry/rule"
	telemetryV1ProfilePath = "/xconfAdminService/telemetry/profile"
	telemetryV2RulePath    = "/xconfAdminService/telemetry/v2/rule"
	telemetryV2ProfilePath = "/xconfAdminService/telemetry/v2/profile"
)

// Telemetry V1 Rule Methods

// ListTelemetryRules retrieves all telemetry rules from xconfadmin (v1)
func (c *Client) ListTelemetryRules(ctx context.Context) ([]*domain.TelemetryRule, error) {
	resp, err := c.baseClient.Get(ctx, telemetryV1RulePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var xconfRules []*TelemetryRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRules); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainRules := make([]*domain.TelemetryRule, len(xconfRules))
	for i, xconfRule := range xconfRules {
		domainRules[i] = XConfRuleToDomainRule(xconfRule)
	}

	return domainRules, nil
}

// GetTelemetryRule retrieves a specific telemetry rule by ID (v1)
func (c *Client) GetTelemetryRule(ctx context.Context, ruleID string) (*domain.TelemetryRule, error) {
	path := fmt.Sprintf("%s/%s", telemetryV1RulePath, ruleID)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("rule not found: %s", ruleID)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var xconfRule TelemetryRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return XConfRuleToDomainRule(&xconfRule), nil
}

// CreateTelemetryRule creates a new telemetry rule (v1)
func (c *Client) CreateTelemetryRule(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	xconfRule := DomainRuleToXConfRule(rule)

	resp, err := c.baseClient.Post(ctx, telemetryV1RulePath, xconfRule)
	if err != nil {
		return nil, fmt.Errorf("failed to create rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var createdRule TelemetryRule
	if err := json.NewDecoder(resp.Body).Decode(&createdRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return XConfRuleToDomainRule(&createdRule), nil
}

// UpdateTelemetryRule updates an existing telemetry rule (v1)
func (c *Client) UpdateTelemetryRule(ctx context.Context, ruleID string, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	rule.ID = ruleID
	xconfRule := DomainRuleToXConfRule(rule)

	resp, err := c.baseClient.Put(ctx, telemetryV1RulePath, xconfRule)
	if err != nil {
		return nil, fmt.Errorf("failed to update rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var updatedRule TelemetryRule
	if err := json.NewDecoder(resp.Body).Decode(&updatedRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return XConfRuleToDomainRule(&updatedRule), nil
}

// DeleteTelemetryRule deletes a telemetry rule (v1)
func (c *Client) DeleteTelemetryRule(ctx context.Context, ruleID string) error {
	path := fmt.Sprintf("%s/%s", telemetryV1RulePath, ruleID)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	return nil
}

// Telemetry V1 Profile Methods

// ListTelemetryProfiles retrieves all telemetry profiles from xconfadmin (v1)
func (c *Client) ListTelemetryProfiles(ctx context.Context) ([]*domain.TelemetryProfile, error) {
	resp, err := c.baseClient.Get(ctx, telemetryV1ProfilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list profiles: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var xconfProfiles []*PermanentTelemetryProfile
	if err := json.NewDecoder(resp.Body).Decode(&xconfProfiles); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainProfiles := make([]*domain.TelemetryProfile, len(xconfProfiles))
	for i, xconfProfile := range xconfProfiles {
		domainProfiles[i] = XConfPermanentProfileToDomainProfile(xconfProfile)
		domainProfiles[i].CreatedAt = time.Now()
		domainProfiles[i].Enabled = true
	}

	return domainProfiles, nil
}

// GetTelemetryProfile retrieves a specific telemetry profile by ID (v1)
func (c *Client) GetTelemetryProfile(ctx context.Context, profileID string) (*domain.TelemetryProfile, error) {
	path := fmt.Sprintf("%s/%s", telemetryV1ProfilePath, profileID)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("profile not found: %s", profileID)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var xconfProfile PermanentTelemetryProfile
	if err := json.NewDecoder(resp.Body).Decode(&xconfProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainProfile := XConfPermanentProfileToDomainProfile(&xconfProfile)
	domainProfile.CreatedAt = time.Now()
	domainProfile.Enabled = true

	return domainProfile, nil
}

// CreateTelemetryProfile creates a new telemetry profile (v1)
func (c *Client) CreateTelemetryProfile(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	xconfProfile := DomainProfileToXConfPermanentProfile(profile)

	resp, err := c.baseClient.Post(ctx, telemetryV1ProfilePath, xconfProfile)
	if err != nil {
		return nil, fmt.Errorf("failed to create profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var createdProfile PermanentTelemetryProfile
	if err := json.NewDecoder(resp.Body).Decode(&createdProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainProfile := XConfPermanentProfileToDomainProfile(&createdProfile)
	domainProfile.CreatedAt = time.Now()
	domainProfile.Enabled = true

	return domainProfile, nil
}

// UpdateTelemetryProfile updates an existing telemetry profile (v1)
func (c *Client) UpdateTelemetryProfile(ctx context.Context, profileID string, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	profile.ID = profileID
	xconfProfile := DomainProfileToXConfPermanentProfile(profile)

	resp, err := c.baseClient.Put(ctx, telemetryV1ProfilePath, xconfProfile)
	if err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var updatedProfile PermanentTelemetryProfile
	if err := json.NewDecoder(resp.Body).Decode(&updatedProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainProfile := XConfPermanentProfileToDomainProfile(&updatedProfile)
	domainProfile.UpdatedAt = time.Now()
	domainProfile.Enabled = true

	return domainProfile, nil
}

// DeleteTelemetryProfile deletes a telemetry profile (v1)
func (c *Client) DeleteTelemetryProfile(ctx context.Context, profileID string) error {
	path := fmt.Sprintf("%s/%s", telemetryV1ProfilePath, profileID)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	return nil
}

// Telemetry V2 Rule Methods

// ListTelemetryTwoRules retrieves all telemetry rules from xconfadmin (v2)
func (c *Client) ListTelemetryTwoRules(ctx context.Context) ([]*domain.TelemetryRule, error) {
	resp, err := c.baseClient.Get(ctx, telemetryV2RulePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list v2 rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRules []*TelemetryTwoRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRules); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainRules := make([]*domain.TelemetryRule, len(xconfRules))
	for i, xconfRule := range xconfRules {
		domainRules[i] = XConfTwoRuleToDomainRule(xconfRule)
	}

	return domainRules, nil
}

// GetTelemetryTwoRule retrieves a specific telemetry rule by ID (v2)
func (c *Client) GetTelemetryTwoRule(ctx context.Context, ruleID string) (*domain.TelemetryRule, error) {
	path := fmt.Sprintf("%s/%s", telemetryV2RulePath, ruleID)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get v2 rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("rule not found: %s", ruleID)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRule TelemetryTwoRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return XConfTwoRuleToDomainRule(&xconfRule), nil
}

// CreateTelemetryTwoRule creates a new telemetry rule (v2)
func (c *Client) CreateTelemetryTwoRule(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	xconfRule := DomainRuleToXConfTwoRule(rule)

	c.logger.Info("creating v2 telemetry rule", "path", telemetryV2RulePath, "rule_id", rule.ID, "rule_name", rule.Name)

	resp, err := c.baseClient.Post(ctx, telemetryV2RulePath, xconfRule)
	if err != nil {
		c.logger.Error("failed to POST v2 rule", "error", err, "path", telemetryV2RulePath)
		return nil, fmt.Errorf("failed to create v2 rule: %w", err)
	}
	defer resp.Body.Close()

	c.logger.Info("v2 rule POST response", "status_code", resp.StatusCode, "path", telemetryV2RulePath)

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var createdRule TelemetryTwoRule
	if err := json.NewDecoder(resp.Body).Decode(&createdRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return XConfTwoRuleToDomainRule(&createdRule), nil
}

// UpdateTelemetryTwoRule updates an existing telemetry rule (v2)
func (c *Client) UpdateTelemetryTwoRule(ctx context.Context, ruleID string, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	rule.ID = ruleID
	xconfRule := DomainRuleToXConfTwoRule(rule)

	resp, err := c.baseClient.Put(ctx, telemetryV2RulePath, xconfRule)
	if err != nil {
		return nil, fmt.Errorf("failed to update v2 rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var updatedRule TelemetryTwoRule
	if err := json.NewDecoder(resp.Body).Decode(&updatedRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return XConfTwoRuleToDomainRule(&updatedRule), nil
}

// DeleteTelemetryTwoRule deletes a telemetry rule (v2)
func (c *Client) DeleteTelemetryTwoRule(ctx context.Context, ruleID string) error {
	path := fmt.Sprintf("%s/%s", telemetryV2RulePath, ruleID)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete v2 rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// Telemetry V2 Profile Methods

// ListTelemetryTwoProfiles retrieves all telemetry profiles from xconfadmin (v2)
func (c *Client) ListTelemetryTwoProfiles(ctx context.Context) ([]*domain.TelemetryProfile, error) {
	resp, err := c.baseClient.Get(ctx, telemetryV2ProfilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list v2 profiles: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfProfiles []*TelemetryTwoProfile
	if err := json.NewDecoder(resp.Body).Decode(&xconfProfiles); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainProfiles := make([]*domain.TelemetryProfile, len(xconfProfiles))
	for i, xconfProfile := range xconfProfiles {
		domainProfiles[i] = XConfTwoProfileToDomainProfile(xconfProfile)
		domainProfiles[i].CreatedAt = time.Now()
		domainProfiles[i].Enabled = true
	}

	return domainProfiles, nil
}

// GetTelemetryTwoProfile retrieves a specific telemetry profile by ID (v2)
func (c *Client) GetTelemetryTwoProfile(ctx context.Context, profileID string) (*domain.TelemetryProfile, error) {
	path := fmt.Sprintf("%s/%s", telemetryV2ProfilePath, profileID)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get v2 profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("profile not found: %s", profileID)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfProfile TelemetryTwoProfile
	if err := json.NewDecoder(resp.Body).Decode(&xconfProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainProfile := XConfTwoProfileToDomainProfile(&xconfProfile)
	domainProfile.CreatedAt = time.Now()
	domainProfile.Enabled = true

	return domainProfile, nil
}

// CreateTelemetryTwoProfile creates a new telemetry profile (v2)
func (c *Client) CreateTelemetryTwoProfile(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	xconfProfile := DomainProfileToXConfTwoProfile(profile)

	// Debug: log the full profile structure being sent to XConf
	profileBytes, _ := json.MarshalIndent(xconfProfile, "", "  ")
	c.logger.Info("creating v2 telemetry profile", "path", telemetryV2ProfilePath, "profile_id", profile.ID, "profile_name", profile.Name, "full_payload", string(profileBytes))

	resp, err := c.baseClient.Post(ctx, telemetryV2ProfilePath, xconfProfile)
	if err != nil {
		c.logger.Error("failed to POST v2 profile", "error", err, "path", telemetryV2ProfilePath)
		return nil, fmt.Errorf("failed to create v2 profile: %w", err)
	}
	defer resp.Body.Close()

	c.logger.Info("v2 profile POST response", "status_code", resp.StatusCode, "path", telemetryV2ProfilePath)

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var createdProfile TelemetryTwoProfile
	if err := json.NewDecoder(resp.Body).Decode(&createdProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainProfile := XConfTwoProfileToDomainProfile(&createdProfile)
	domainProfile.CreatedAt = time.Now()
	domainProfile.Enabled = true

	return domainProfile, nil
}

// UpdateTelemetryTwoProfile updates an existing telemetry profile (v2)
func (c *Client) UpdateTelemetryTwoProfile(ctx context.Context, profileID string, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	profile.ID = profileID
	xconfProfile := DomainProfileToXConfTwoProfile(profile)

	resp, err := c.baseClient.Put(ctx, telemetryV2ProfilePath, xconfProfile)
	if err != nil {
		return nil, fmt.Errorf("failed to update v2 profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var updatedProfile TelemetryTwoProfile
	if err := json.NewDecoder(resp.Body).Decode(&updatedProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	domainProfile := XConfTwoProfileToDomainProfile(&updatedProfile)
	domainProfile.UpdatedAt = time.Now()
	domainProfile.Enabled = true

	return domainProfile, nil
}

// DeleteTelemetryTwoProfile deletes a telemetry profile (v2)
func (c *Client) DeleteTelemetryTwoProfile(ctx context.Context, profileID string) error {
	path := fmt.Sprintf("%s/%s", telemetryV2ProfilePath, profileID)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete v2 profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// V2 Handler Interface Compatibility Methods
// These methods work directly with XConf V2 structures (no domain conversion)
// to preserve V2-specific fields

// ListTelemetryRulesV2 returns raw XConf V2 rules as interface{}
func (c *Client) ListTelemetryRulesV2(ctx context.Context) (interface{}, error) {
	resp, err := c.baseClient.Get(ctx, telemetryV2RulePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list v2 rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRules []*TelemetryTwoRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRules); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return xconfRules, nil
}

// GetTelemetryRuleV2 returns a raw XConf V2 rule as interface{}
func (c *Client) GetTelemetryRuleV2(ctx context.Context, ruleID string) (interface{}, error) {
	path := fmt.Sprintf("%s/%s", telemetryV2RulePath, ruleID)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get v2 rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("rule not found: %s", ruleID)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRule TelemetryTwoRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &xconfRule, nil
}

// CreateTelemetryRuleV2 creates a V2 rule from generic data
func (c *Client) CreateTelemetryRuleV2(ctx context.Context, data interface{}) (interface{}, error) {
	// Convert generic data to XConf V2 rule structure
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal rule data: %w", err)
	}

	var xconfRule TelemetryTwoRule
	if err := json.Unmarshal(dataBytes, &xconfRule); err != nil {
		return nil, fmt.Errorf("failed to unmarshal rule data: %w", err)
	}

	c.logger.Info("creating v2 telemetry rule", "path", telemetryV2RulePath, "rule_id", xconfRule.ID, "rule_name", xconfRule.Name)

	resp, err := c.baseClient.Post(ctx, telemetryV2RulePath, xconfRule)
	if err != nil {
		c.logger.Error("failed to POST v2 rule", "error", err, "path", telemetryV2RulePath)
		return nil, fmt.Errorf("failed to create v2 rule: %w", err)
	}
	defer resp.Body.Close()

	c.logger.Info("v2 rule POST response", "status_code", resp.StatusCode, "path", telemetryV2RulePath)

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var createdRule TelemetryTwoRule
	if err := json.NewDecoder(resp.Body).Decode(&createdRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &createdRule, nil
}

// UpdateTelemetryRuleV2 updates a V2 rule from generic data
func (c *Client) UpdateTelemetryRuleV2(ctx context.Context, ruleID string, data interface{}) (interface{}, error) {
	// Convert generic data to XConf V2 rule structure
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal rule data: %w", err)
	}

	var xconfRule TelemetryTwoRule
	if err := json.Unmarshal(dataBytes, &xconfRule); err != nil {
		return nil, fmt.Errorf("failed to unmarshal rule data: %w", err)
	}
	xconfRule.ID = ruleID

	resp, err := c.baseClient.Put(ctx, telemetryV2RulePath, xconfRule)
	if err != nil {
		return nil, fmt.Errorf("failed to update v2 rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var updatedRule TelemetryTwoRule
	if err := json.NewDecoder(resp.Body).Decode(&updatedRule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &updatedRule, nil
}

// DeleteTelemetryRuleV2 deletes a v2 rule
func (c *Client) DeleteTelemetryRuleV2(ctx context.Context, ruleID string) error {
	path := fmt.Sprintf("%s/%s", telemetryV2RulePath, ruleID)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete v2 rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// ListTelemetryProfilesV2 returns raw XConf V2 profiles as interface{}
func (c *Client) ListTelemetryProfilesV2(ctx context.Context) (interface{}, error) {
	resp, err := c.baseClient.Get(ctx, telemetryV2ProfilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list v2 profiles: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfProfiles []*TelemetryTwoProfile
	if err := json.NewDecoder(resp.Body).Decode(&xconfProfiles); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return xconfProfiles, nil
}

// GetTelemetryProfileV2 returns a raw XConf V2 profile as interface{}
func (c *Client) GetTelemetryProfileV2(ctx context.Context, profileID string) (interface{}, error) {
	path := fmt.Sprintf("%s/%s", telemetryV2ProfilePath, profileID)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get v2 profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("profile not found: %s", profileID)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfProfile TelemetryTwoProfile
	if err := json.NewDecoder(resp.Body).Decode(&xconfProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &xconfProfile, nil
}

// CreateTelemetryProfileV2 creates a V2 profile from generic data
func (c *Client) CreateTelemetryProfileV2(ctx context.Context, data interface{}) (interface{}, error) {
	// Convert generic data to XConf V2 profile structure
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal profile data: %w", err)
	}

	var xconfProfile TelemetryTwoProfile
	if err := json.Unmarshal(dataBytes, &xconfProfile); err != nil {
		return nil, fmt.Errorf("failed to unmarshal profile data: %w", err)
	}

	c.logger.Info("creating v2 telemetry profile", "path", telemetryV2ProfilePath, "profile_id", xconfProfile.ID, "profile_name", xconfProfile.Name)

	resp, err := c.baseClient.Post(ctx, telemetryV2ProfilePath, xconfProfile)
	if err != nil {
		c.logger.Error("failed to POST v2 profile", "error", err, "path", telemetryV2ProfilePath)
		return nil, fmt.Errorf("failed to create v2 profile: %w", err)
	}
	defer resp.Body.Close()

	c.logger.Info("v2 profile POST response", "status_code", resp.StatusCode, "path", telemetryV2ProfilePath)

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var createdProfile TelemetryTwoProfile
	if err := json.NewDecoder(resp.Body).Decode(&createdProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &createdProfile, nil
}

// UpdateTelemetryProfileV2 updates a V2 profile from generic data
func (c *Client) UpdateTelemetryProfileV2(ctx context.Context, profileID string, data interface{}) (interface{}, error) {
	// Convert generic data to XConf V2 profile structure
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal profile data: %w", err)
	}

	var xconfProfile TelemetryTwoProfile
	if err := json.Unmarshal(dataBytes, &xconfProfile); err != nil {
		return nil, fmt.Errorf("failed to unmarshal profile data: %w", err)
	}
	xconfProfile.ID = profileID

	resp, err := c.baseClient.Put(ctx, telemetryV2ProfilePath, xconfProfile)
	if err != nil {
		return nil, fmt.Errorf("failed to update v2 profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var updatedProfile TelemetryTwoProfile
	if err := json.NewDecoder(resp.Body).Decode(&updatedProfile); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &updatedProfile, nil
}

// DeleteTelemetryProfileV2 deletes a v2 profile
func (c *Client) DeleteTelemetryProfileV2(ctx context.Context, profileID string) error {
	path := fmt.Sprintf("%s/%s", telemetryV2ProfilePath, profileID)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete v2 profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
