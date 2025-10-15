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
	environmentPath = "/xconfAdminService/environment"
)

// ListEnvironments retrieves all environments from XConfAdmin
func (c *Client) ListEnvironments(ctx context.Context) ([]*domain.Environment, error) {
	resp, err := c.baseClient.Get(ctx, environmentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to list environments: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfEnvs []*XConfEnvironment
	if err := json.NewDecoder(resp.Body).Decode(&xconfEnvs); err != nil {
		return nil, fmt.Errorf("failed to decode environments response: %w", err)
	}

	return XConfEnvironmentsListToDomain(xconfEnvs), nil
}

// CreateEnvironment creates a new environment in XConfAdmin
func (c *Client) CreateEnvironment(ctx context.Context, env *domain.Environment) error {
	if env == nil {
		return fmt.Errorf("environment cannot be nil")
	}

	xconfEnv := DomainEnvironmentToXConf(env)

	resp, err := c.baseClient.Post(ctx, environmentPath, xconfEnv)
	if err != nil {
		return fmt.Errorf("failed to create environment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// UpdateEnvironment updates an existing environment in XConfAdmin
func (c *Client) UpdateEnvironment(ctx context.Context, env *domain.Environment) error {
	if env == nil {
		return fmt.Errorf("environment cannot be nil")
	}

	xconfEnv := DomainEnvironmentToXConf(env)

	resp, err := c.baseClient.Put(ctx, environmentPath, xconfEnv)
	if err != nil {
		return fmt.Errorf("failed to update environment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// DeleteEnvironment deletes an environment from XConfAdmin
func (c *Client) DeleteEnvironment(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("environment ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", environmentPath, id)
	resp, err := c.baseClient.Delete(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to delete environment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetEnvironment retrieves a specific environment from XConfAdmin
func (c *Client) GetEnvironment(ctx context.Context, id string) (*domain.Environment, error) {
	if id == "" {
		return nil, fmt.Errorf("environment ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", environmentPath, id)
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to get environment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("environment not found: %s", id)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfEnv XConfEnvironment
	if err := json.NewDecoder(resp.Body).Decode(&xconfEnv); err != nil {
		return nil, fmt.Errorf("failed to decode environment response: %w", err)
	}

	return XConfEnvironmentToDomain(&xconfEnv), nil
}
