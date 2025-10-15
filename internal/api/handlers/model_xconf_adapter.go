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

// XConfModelClient adapter for Model operations
type XConfModelClient struct {
	client *xconfadmin.Client
}

// NewXConfModelClient creates a new model client adapter
func NewXConfModelClient(client *xconfadmin.Client) *XConfModelClient {
	return &XConfModelClient{client: client}
}

func (c *XConfModelClient) ListModels(ctx context.Context) ([]*domain.Model, error) {
	return c.client.ListModels(ctx)
}

func (c *XConfModelClient) GetModel(ctx context.Context, id string) (*domain.Model, error) {
	return c.client.GetModel(ctx, id)
}

func (c *XConfModelClient) CreateModel(ctx context.Context, model *domain.Model) error {
	return c.client.CreateModel(ctx, model)
}

func (c *XConfModelClient) UpdateModel(ctx context.Context, model *domain.Model) error {
	return c.client.UpdateModel(ctx, model)
}

func (c *XConfModelClient) DeleteModel(ctx context.Context, id string) error {
	return c.client.DeleteModel(ctx, id)
}
