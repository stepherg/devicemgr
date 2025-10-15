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
	modelPath = "/xconfAdminService/model"
)

// ListModels retrieves all models from XConfAdmin
func (c *Client) ListModels(ctx context.Context) ([]*domain.Model, error) {
	resp, err := c.baseClient.Get(ctx, modelPath)
	if err != nil {
		return nil, fmt.Errorf("failed to list models: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfModels []*XConfModel
	if err := json.NewDecoder(resp.Body).Decode(&xconfModels); err != nil {
		return nil, fmt.Errorf("failed to decode models response: %w", err)
	}

	return XConfModelsListToDomain(xconfModels), nil
}

// CreateModel creates a new model in XConfAdmin
func (c *Client) CreateModel(ctx context.Context, model *domain.Model) error {
	if model == nil {
		return fmt.Errorf("model cannot be nil")
	}

	xconfModel := DomainModelToXConf(model)

	resp, err := c.baseClient.Post(ctx, modelPath, xconfModel)
	if err != nil {
		return fmt.Errorf("failed to create model: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// UpdateModel updates an existing model in XConfAdmin
func (c *Client) UpdateModel(ctx context.Context, model *domain.Model) error {
	if model == nil {
		return fmt.Errorf("model cannot be nil")
	}

	xconfModel := DomainModelToXConf(model)

	resp, err := c.baseClient.Put(ctx, modelPath, xconfModel)
	if err != nil {
		return fmt.Errorf("failed to update model: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return nil
}

// DeleteModel deletes a model from XConfAdmin
func (c *Client) DeleteModel(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("model ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", modelPath, id)
	resp, err := c.baseClient.Delete(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to delete model: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetModel retrieves a specific model from XConfAdmin
func (c *Client) GetModel(ctx context.Context, id string) (*domain.Model, error) {
	if id == "" {
		return nil, fmt.Errorf("model ID cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", modelPath, id)
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to get model: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("model not found: %s", id)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfModel XConfModel
	if err := json.NewDecoder(resp.Body).Decode(&xconfModel); err != nil {
		return nil, fmt.Errorf("failed to decode model response: %w", err)
	}

	return XConfModelToDomain(&xconfModel), nil
}
