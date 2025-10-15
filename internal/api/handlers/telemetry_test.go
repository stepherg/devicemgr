package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
)

// mockTelemetryClient implements TelemetryClient interface for testing
type mockTelemetryClient struct {
	listRulesFunc     func(ctx context.Context) ([]*domain.TelemetryRule, error)
	getRuleFunc       func(ctx context.Context, ruleID string) (*domain.TelemetryRule, error)
	createRuleFunc    func(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error)
	updateRuleFunc    func(ctx context.Context, ruleID string, rule *domain.TelemetryRule) (*domain.TelemetryRule, error)
	deleteRuleFunc    func(ctx context.Context, ruleID string) error
	listProfilesFunc  func(ctx context.Context) ([]*domain.TelemetryProfile, error)
	getProfileFunc    func(ctx context.Context, profileID string) (*domain.TelemetryProfile, error)
	createProfileFunc func(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error)
	updateProfileFunc func(ctx context.Context, profileID string, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error)
	deleteProfileFunc func(ctx context.Context, profileID string) error
}

func (m *mockTelemetryClient) ListRules(ctx context.Context) ([]*domain.TelemetryRule, error) {
	if m.listRulesFunc != nil {
		return m.listRulesFunc(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *mockTelemetryClient) GetRule(ctx context.Context, ruleID string) (*domain.TelemetryRule, error) {
	if m.getRuleFunc != nil {
		return m.getRuleFunc(ctx, ruleID)
	}
	return nil, errors.New("not implemented")
}

func (m *mockTelemetryClient) CreateRule(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	if m.createRuleFunc != nil {
		return m.createRuleFunc(ctx, rule)
	}
	return nil, errors.New("not implemented")
}

func (m *mockTelemetryClient) UpdateRule(ctx context.Context, ruleID string, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	if m.updateRuleFunc != nil {
		return m.updateRuleFunc(ctx, ruleID, rule)
	}
	return nil, errors.New("not implemented")
}

func (m *mockTelemetryClient) DeleteRule(ctx context.Context, ruleID string) error {
	if m.deleteRuleFunc != nil {
		return m.deleteRuleFunc(ctx, ruleID)
	}
	return errors.New("not implemented")
}

func (m *mockTelemetryClient) ListProfiles(ctx context.Context) ([]*domain.TelemetryProfile, error) {
	if m.listProfilesFunc != nil {
		return m.listProfilesFunc(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *mockTelemetryClient) GetProfile(ctx context.Context, profileID string) (*domain.TelemetryProfile, error) {
	if m.getProfileFunc != nil {
		return m.getProfileFunc(ctx, profileID)
	}
	return nil, errors.New("not implemented")
}

func (m *mockTelemetryClient) CreateProfile(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	if m.createProfileFunc != nil {
		return m.createProfileFunc(ctx, profile)
	}
	return nil, errors.New("not implemented")
}

func (m *mockTelemetryClient) UpdateProfile(ctx context.Context, profileID string, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	if m.updateProfileFunc != nil {
		return m.updateProfileFunc(ctx, profileID, profile)
	}
	return nil, errors.New("not implemented")
}

func (m *mockTelemetryClient) DeleteProfile(ctx context.Context, profileID string) error {
	if m.deleteProfileFunc != nil {
		return m.deleteProfileFunc(ctx, profileID)
	}
	return errors.New("not implemented")
}

// ========== Telemetry Rule Tests ==========

func TestListRules(t *testing.T) {
	tests := []struct {
		name           string
		mockRules      []*domain.TelemetryRule
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name: "successful rule listing",
			mockRules: []*domain.TelemetryRule{
				{
					ID:          "550e8400-e29b-41d4-a716-446655440001",
					Name:        "Log Collection Rule",
					Description: "Collect device logs hourly",
					Type:        "log",
					Active:      true,
					Schedule:    "0 * * * *",
					Priority:    10,
				},
				{
					ID:       "550e8400-e29b-41d4-a716-446655440002",
					Name:     "Metric Collection Rule",
					Type:     "metric",
					Active:   true,
					Priority: 5,
				},
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var rules []*domain.TelemetryRule
				if err := json.Unmarshal(body, &rules); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(rules) != 2 {
					t.Errorf("Expected 2 rules, got %d", len(rules))
				}
				if rules[0].Name != "Log Collection Rule" {
					t.Errorf("Expected rule name 'Log Collection Rule', got %s", rules[0].Name)
				}
			},
		},
		{
			name:           "empty rule list",
			mockRules:      []*domain.TelemetryRule{},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var rules []*domain.TelemetryRule
				if err := json.Unmarshal(body, &rules); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(rules) != 0 {
					t.Errorf("Expected empty rule list, got %d items", len(rules))
				}
			},
		},
		{
			name:           "service unavailable",
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTelemetryClient{
				listRulesFunc: func(ctx context.Context) ([]*domain.TelemetryRule, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockRules, nil
				},
			}

			handler := NewTelemetryHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/telemetry/rules", nil)
			w := httptest.NewRecorder()

			handler.ListRules(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestCreateRule(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockReturn     *domain.TelemetryRule
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name: "successful rule creation",
			requestBody: TelemetryRuleRequest{
				Name:        "Test Rule",
				Type:        "metric",
				Description: "Test metric collection",
				Schedule:    "0 * * * *",
				Active:      boolPtr(true),
				Priority:    intPtr(10),
			},
			mockReturn: &domain.TelemetryRule{
				ID:          "550e8400-e29b-41d4-a716-446655440001",
				Name:        "Test Rule",
				Type:        "metric",
				Description: "Test metric collection",
				Schedule:    "0 * * * *",
				Active:      true,
				Priority:    10,
				CreatedAt:   time.Now(),
			},
			expectedStatus: http.StatusCreated,
			validateBody: func(t *testing.T, body []byte) {
				var rule domain.TelemetryRule
				if err := json.Unmarshal(body, &rule); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if rule.Name != "Test Rule" {
					t.Errorf("Expected rule name 'Test Rule', got %s", rule.Name)
				}
				if rule.Type != "metric" {
					t.Errorf("Expected type 'metric', got %s", rule.Type)
				}
			},
		},
		{
			name: "missing required field - name",
			requestBody: TelemetryRuleRequest{
				Type: "metric",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing required field - type",
			requestBody: TelemetryRuleRequest{
				Name: "Test Rule",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service unavailable",
			requestBody: TelemetryRuleRequest{
				Name: "Test Rule",
				Type: "metric",
			},
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			var err error
			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tt.requestBody)
				if err != nil {
					t.Fatalf("Failed to marshal request body: %v", err)
				}
			}

			mockClient := &mockTelemetryClient{
				createRuleFunc: func(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockReturn, nil
				},
			}

			handler := NewTelemetryHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/rules", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CreateRule(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestGetRule(t *testing.T) {
	tests := []struct {
		name           string
		ruleID         string
		mockReturn     *domain.TelemetryRule
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name:   "successful rule retrieval",
			ruleID: "550e8400-e29b-41d4-a716-446655440001",
			mockReturn: &domain.TelemetryRule{
				ID:          "550e8400-e29b-41d4-a716-446655440001",
				Name:        "Test Rule",
				Type:        "metric",
				Description: "Test description",
				Active:      true,
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var rule domain.TelemetryRule
				if err := json.Unmarshal(body, &rule); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if rule.Name != "Test Rule" {
					t.Errorf("Expected rule name 'Test Rule', got %s", rule.Name)
				}
			},
		},
		{
			name:           "invalid UUID format",
			ruleID:         "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "rule not found",
			ruleID:         "550e8400-e29b-41d4-a716-446655440001",
			mockError:      domain.ErrNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "service unavailable",
			ruleID:         "550e8400-e29b-41d4-a716-446655440001",
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTelemetryClient{
				getRuleFunc: func(ctx context.Context, ruleID string) (*domain.TelemetryRule, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockReturn, nil
				},
			}

			handler := NewTelemetryHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/telemetry/rules/"+tt.ruleID, nil)
			req.SetPathValue("ruleId", tt.ruleID)
			w := httptest.NewRecorder()

			handler.GetRule(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestDeleteRule(t *testing.T) {
	tests := []struct {
		name           string
		ruleID         string
		mockError      error
		expectedStatus int
	}{
		{
			name:           "successful rule deletion",
			ruleID:         "550e8400-e29b-41d4-a716-446655440001",
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "invalid UUID format",
			ruleID:         "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "rule not found",
			ruleID:         "550e8400-e29b-41d4-a716-446655440001",
			mockError:      domain.ErrNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "service unavailable",
			ruleID:         "550e8400-e29b-41d4-a716-446655440001",
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTelemetryClient{
				deleteRuleFunc: func(ctx context.Context, ruleID string) error {
					return tt.mockError
				},
			}

			handler := NewTelemetryHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/telemetry/rules/"+tt.ruleID, nil)
			req.SetPathValue("ruleId", tt.ruleID)
			w := httptest.NewRecorder()

			handler.DeleteRule(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

// ========== Telemetry Profile Tests ==========

func TestListProfiles(t *testing.T) {
	tests := []struct {
		name           string
		mockProfiles   []*domain.TelemetryProfile
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name: "successful profile listing",
			mockProfiles: []*domain.TelemetryProfile{
				{
					ID:             "550e8400-e29b-41d4-a716-446655440001",
					Name:           "Production Profile",
					Enabled:        true,
					UploadURL:      "https://telemetry.example.com/upload",
					UploadInterval: 300,
					UploadProtocol: "HTTPS",
				},
				{
					ID:             "550e8400-e29b-41d4-a716-446655440002",
					Name:           "Test Profile",
					Enabled:        false,
					UploadURL:      "https://test-telemetry.example.com/upload",
					UploadInterval: 60,
					UploadProtocol: "HTTP",
				},
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var profiles []*domain.TelemetryProfile
				if err := json.Unmarshal(body, &profiles); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(profiles) != 2 {
					t.Errorf("Expected 2 profiles, got %d", len(profiles))
				}
			},
		},
		{
			name:           "empty profile list",
			mockProfiles:   []*domain.TelemetryProfile{},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "service unavailable",
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTelemetryClient{
				listProfilesFunc: func(ctx context.Context) ([]*domain.TelemetryProfile, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockProfiles, nil
				},
			}

			handler := NewTelemetryHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/telemetry/profiles", nil)
			w := httptest.NewRecorder()

			handler.ListProfiles(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestCreateProfile(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockReturn     *domain.TelemetryProfile
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name: "successful profile creation",
			requestBody: TelemetryProfileRequest{
				Name:           "Test Profile",
				UploadURL:      "https://telemetry.example.com/upload",
				UploadInterval: 300,
				UploadProtocol: "HTTPS",
				Enabled:        boolPtr(true),
			},
			mockReturn: &domain.TelemetryProfile{
				ID:             "550e8400-e29b-41d4-a716-446655440001",
				Name:           "Test Profile",
				UploadURL:      "https://telemetry.example.com/upload",
				UploadInterval: 300,
				UploadProtocol: "HTTPS",
				Enabled:        true,
				CreatedAt:      time.Now(),
			},
			expectedStatus: http.StatusCreated,
			validateBody: func(t *testing.T, body []byte) {
				var profile domain.TelemetryProfile
				if err := json.Unmarshal(body, &profile); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if profile.Name != "Test Profile" {
					t.Errorf("Expected profile name 'Test Profile', got %s", profile.Name)
				}
			},
		},
		{
			name: "missing required field - name",
			requestBody: TelemetryProfileRequest{
				UploadURL:      "https://telemetry.example.com/upload",
				UploadProtocol: "HTTPS",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing required field - upload URL",
			requestBody: TelemetryProfileRequest{
				Name:           "Test Profile",
				UploadProtocol: "HTTPS",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing required field - upload protocol",
			requestBody: TelemetryProfileRequest{
				Name:      "Test Profile",
				UploadURL: "https://telemetry.example.com/upload",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "invalid URL format",
			requestBody: TelemetryProfileRequest{
				Name:           "Test Profile",
				UploadURL:      "not-a-valid-url",
				UploadProtocol: "HTTPS",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service unavailable",
			requestBody: TelemetryProfileRequest{
				Name:           "Test Profile",
				UploadURL:      "https://telemetry.example.com/upload",
				UploadProtocol: "HTTPS",
			},
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			var err error
			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tt.requestBody)
				if err != nil {
					t.Fatalf("Failed to marshal request body: %v", err)
				}
			}

			mockClient := &mockTelemetryClient{
				createProfileFunc: func(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockReturn, nil
				},
			}

			handler := NewTelemetryHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/profiles", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CreateProfile(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestGetProfile(t *testing.T) {
	tests := []struct {
		name           string
		profileID      string
		mockReturn     *domain.TelemetryProfile
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name:      "successful profile retrieval",
			profileID: "550e8400-e29b-41d4-a716-446655440001",
			mockReturn: &domain.TelemetryProfile{
				ID:             "550e8400-e29b-41d4-a716-446655440001",
				Name:           "Test Profile",
				UploadURL:      "https://telemetry.example.com/upload",
				UploadProtocol: "HTTPS",
				Enabled:        true,
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var profile domain.TelemetryProfile
				if err := json.Unmarshal(body, &profile); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if profile.Name != "Test Profile" {
					t.Errorf("Expected profile name 'Test Profile', got %s", profile.Name)
				}
			},
		},
		{
			name:           "invalid UUID format",
			profileID:      "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "profile not found",
			profileID:      "550e8400-e29b-41d4-a716-446655440001",
			mockError:      domain.ErrNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "service unavailable",
			profileID:      "550e8400-e29b-41d4-a716-446655440001",
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTelemetryClient{
				getProfileFunc: func(ctx context.Context, profileID string) (*domain.TelemetryProfile, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockReturn, nil
				},
			}

			handler := NewTelemetryHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/telemetry/profiles/"+tt.profileID, nil)
			req.SetPathValue("profileId", tt.profileID)
			w := httptest.NewRecorder()

			handler.GetProfile(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestDeleteProfile(t *testing.T) {
	tests := []struct {
		name           string
		profileID      string
		mockError      error
		expectedStatus int
	}{
		{
			name:           "successful profile deletion",
			profileID:      "550e8400-e29b-41d4-a716-446655440001",
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "invalid UUID format",
			profileID:      "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "profile not found",
			profileID:      "550e8400-e29b-41d4-a716-446655440001",
			mockError:      domain.ErrNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "service unavailable",
			profileID:      "550e8400-e29b-41d4-a716-446655440001",
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTelemetryClient{
				deleteProfileFunc: func(ctx context.Context, profileID string) error {
					return tt.mockError
				},
			}

			handler := NewTelemetryHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/telemetry/profiles/"+tt.profileID, nil)
			req.SetPathValue("profileId", tt.profileID)
			w := httptest.NewRecorder()

			handler.DeleteProfile(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

// Helper functions

func boolPtr(b bool) *bool {
	return &b
}

func intPtr(i int) *int {
	return &i
}
