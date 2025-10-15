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

// XConfModel represents device model structure from XConfAdmin
type XConfModel struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	// Updated timestamp in Unix milliseconds
	Updated int64 `json:"updated,omitempty"`
}

// ModelResponse represents the response structure for model endpoints
type ModelResponse struct {
	Model *XConfModel `json:"model,omitempty"`
}

// ModelListResponse represents the response structure for list model endpoints
type ModelListResponse struct {
	Models []*XConfModel `json:"models,omitempty"`
}
