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

// DomainEnvironmentToXConf converts domain Environment to XConfAdmin structure
func DomainEnvironmentToXConf(env *domain.Environment) *XConfEnvironment {
	if env == nil {
		return nil
	}

	xconfEnv := &XConfEnvironment{
		ID:          env.ID,
		Description: env.Description,
	}

	if !env.UpdatedAt.IsZero() {
		xconfEnv.Updated = env.UpdatedAt.UnixMilli()
	}

	return xconfEnv
}

// XConfEnvironmentToDomain converts XConfAdmin Environment to domain structure
func XConfEnvironmentToDomain(xconfEnv *XConfEnvironment) *domain.Environment {
	if xconfEnv == nil {
		return nil
	}

	env := &domain.Environment{
		ID:          xconfEnv.ID,
		Description: xconfEnv.Description,
	}

	if xconfEnv.Updated > 0 {
		env.UpdatedAt = time.UnixMilli(xconfEnv.Updated)
	}

	return env
}

// XConfEnvironmentsListToDomain converts a list of XConfAdmin environments to domain environments
func XConfEnvironmentsListToDomain(xconfEnvs []*XConfEnvironment) []*domain.Environment {
	if xconfEnvs == nil {
		return nil
	}

	envs := make([]*domain.Environment, 0, len(xconfEnvs))
	for _, xconfEnv := range xconfEnvs {
		if env := XConfEnvironmentToDomain(xconfEnv); env != nil {
			envs = append(envs, env)
		}
	}

	return envs
}
