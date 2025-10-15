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

// DomainModelToXConf converts domain Model to XConfAdmin structure
func DomainModelToXConf(model *domain.Model) *XConfModel {
	if model == nil {
		return nil
	}

	xconfModel := &XConfModel{
		ID:          model.ID,
		Description: model.Description,
	}

	if !model.UpdatedAt.IsZero() {
		xconfModel.Updated = model.UpdatedAt.UnixMilli()
	}

	return xconfModel
}

// XConfModelToDomain converts XConfAdmin Model to domain structure
func XConfModelToDomain(xconfModel *XConfModel) *domain.Model {
	if xconfModel == nil {
		return nil
	}

	model := &domain.Model{
		ID:          xconfModel.ID,
		Description: xconfModel.Description,
	}

	if xconfModel.Updated > 0 {
		model.UpdatedAt = time.UnixMilli(xconfModel.Updated)
	}

	return model
}

// XConfModelsListToDomain converts a list of XConfAdmin models to domain models
func XConfModelsListToDomain(xconfModels []*XConfModel) []*domain.Model {
	if xconfModels == nil {
		return nil
	}

	models := make([]*domain.Model, 0, len(xconfModels))
	for _, xconfModel := range xconfModels {
		if model := XConfModelToDomain(xconfModel); model != nil {
			models = append(models, model)
		}
	}

	return models
}
