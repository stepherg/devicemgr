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

// XConfEnvironmentClient adapter for Environment operations
type XConfEnvironmentClient struct {
	client *xconfadmin.Client
}

// NewXConfEnvironmentClient creates a new environment client adapter
func NewXConfEnvironmentClient(client *xconfadmin.Client) *XConfEnvironmentClient {
	return &XConfEnvironmentClient{client: client}
}

func (c *XConfEnvironmentClient) ListEnvironments(ctx context.Context) ([]*domain.Environment, error) {
	return c.client.ListEnvironments(ctx)
}

func (c *XConfEnvironmentClient) GetEnvironment(ctx context.Context, id string) (*domain.Environment, error) {
	return c.client.GetEnvironment(ctx, id)
}

func (c *XConfEnvironmentClient) CreateEnvironment(ctx context.Context, env *domain.Environment) error {
	return c.client.CreateEnvironment(ctx, env)
}

func (c *XConfEnvironmentClient) UpdateEnvironment(ctx context.Context, env *domain.Environment) error {
	return c.client.UpdateEnvironment(ctx, env)
}

func (c *XConfEnvironmentClient) DeleteEnvironment(ctx context.Context, id string) error {
	return c.client.DeleteEnvironment(ctx, id)
}
