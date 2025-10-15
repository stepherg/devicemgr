package xconfadmin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/stepherg/devicemgr/internal/domain"
)

// RFC API paths
const (
	rfcFeaturePath       = "/xconfAdminService/rfc/feature"
	rfcFeatureByIDPath   = "/xconfAdminService/rfc/feature/%s"
	rfcFeatureFilterPath = "/xconfAdminService/rfc/feature/filtered"
	rfcFeatureBulkPath   = "/xconfAdminService/rfc/feature/entities"
	rfcFeatureTestPath   = "/xconfAdminService/rfc/feature/test"
	rfcFeatureExportPath = "/xconfAdminService/rfc/feature/export"
	rfcFeatureImportPath = "/xconfAdminService/rfc/feature/import"

	rfcFeatureRulePath       = "/xconfAdminService/rfc/featurerule"
	rfcFeatureRuleByIDPath   = "/xconfAdminService/rfc/featurerule/%s"
	rfcFeatureRuleFilterPath = "/xconfAdminService/rfc/featurerule/filtered"
	rfcFeatureRuleBulkPath   = "/xconfAdminService/rfc/featurerule/entities"
	rfcFeatureRuleTestPath   = "/xconfAdminService/rfc/featurerule/test"
	rfcFeatureRuleExportPath = "/xconfAdminService/rfc/featurerule/export"
	rfcFeatureRuleImportPath = "/xconfAdminService/rfc/featurerule/import"
)

// ==================== RFCFeature Operations ====================

// ListRFCFeatures retrieves all RFC features
func (c *Client) ListRFCFeatures(ctx context.Context) ([]*domain.RFCFeature, error) {
	resp, err := c.baseClient.Get(ctx, rfcFeaturePath)
	if err != nil {
		return nil, fmt.Errorf("list rfc features: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfFeatures []*RFCFeature
	if err := json.NewDecoder(resp.Body).Decode(&xconfFeatures); err != nil {
		return nil, fmt.Errorf("decode rfc features response: %w", err)
	}

	domainFeatures := make([]*domain.RFCFeature, len(xconfFeatures))
	for i, xf := range xconfFeatures {
		domainFeatures[i] = XConfRFCFeatureToDomain(xf)
	}
	return domainFeatures, nil
}

// CreateRFCFeature creates a new RFC feature
func (c *Client) CreateRFCFeature(ctx context.Context, feature *domain.RFCFeature) error {
	xconfFeature := DomainRFCFeatureToXConf(feature)

	// Debug logging
	if debugPayload, err := json.MarshalIndent(xconfFeature, "", "  "); err == nil {
		c.logger.Debug("creating rfc feature", "full_payload", string(debugPayload))
	}

	resp, err := c.baseClient.Post(ctx, rfcFeaturePath, xconfFeature)
	if err != nil {
		return fmt.Errorf("create rfc feature: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetRFCFeature retrieves a specific RFC feature by ID
func (c *Client) GetRFCFeature(ctx context.Context, id string) (*domain.RFCFeature, error) {
	path := fmt.Sprintf(rfcFeatureByIDPath, id)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get rfc feature %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfFeature RFCFeature
	if err := json.NewDecoder(resp.Body).Decode(&xconfFeature); err != nil {
		return nil, fmt.Errorf("decode rfc feature response: %w", err)
	}

	return XConfRFCFeatureToDomain(&xconfFeature), nil
}

// UpdateRFCFeature updates an existing RFC feature
func (c *Client) UpdateRFCFeature(ctx context.Context, id string, feature *domain.RFCFeature) error {
	xconfFeature := DomainRFCFeatureToXConf(feature)
	path := fmt.Sprintf(rfcFeatureByIDPath, id)
	resp, err := c.baseClient.Put(ctx, path, xconfFeature)
	if err != nil {
		return fmt.Errorf("update rfc feature %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteRFCFeature deletes an RFC feature by ID
func (c *Client) DeleteRFCFeature(ctx context.Context, id string) error {
	path := fmt.Sprintf(rfcFeatureByIDPath, id)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("delete rfc feature %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// FilterRFCFeatures retrieves RFC features matching filter criteria
func (c *Client) FilterRFCFeatures(ctx context.Context, filter map[string]interface{}) ([]*domain.RFCFeature, error) {
	resp, err := c.baseClient.Post(ctx, rfcFeatureFilterPath, filter)
	if err != nil {
		return nil, fmt.Errorf("filter rfc features: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfFeatures []*RFCFeature
	if err := json.NewDecoder(resp.Body).Decode(&xconfFeatures); err != nil {
		return nil, fmt.Errorf("decode filter response: %w", err)
	}

	domainFeatures := make([]*domain.RFCFeature, len(xconfFeatures))
	for i, xf := range xconfFeatures {
		domainFeatures[i] = XConfRFCFeatureToDomain(xf)
	}
	return domainFeatures, nil
}

// BulkCreateRFCFeatures creates multiple RFC features
func (c *Client) BulkCreateRFCFeatures(ctx context.Context, features []*domain.RFCFeature) error {
	xconfFeatures := make([]*RFCFeature, len(features))
	for i, f := range features {
		xconfFeatures[i] = DomainRFCFeatureToXConf(f)
	}

	resp, err := c.baseClient.Post(ctx, rfcFeatureBulkPath, xconfFeatures)
	if err != nil {
		return fmt.Errorf("bulk create rfc features: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// BulkUpdateRFCFeatures updates multiple RFC features
func (c *Client) BulkUpdateRFCFeatures(ctx context.Context, features []*domain.RFCFeature) error {
	xconfFeatures := make([]*RFCFeature, len(features))
	for i, f := range features {
		xconfFeatures[i] = DomainRFCFeatureToXConf(f)
	}

	resp, err := c.baseClient.Put(ctx, rfcFeatureBulkPath, xconfFeatures)
	if err != nil {
		return fmt.Errorf("bulk update rfc features: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// TestRFCFeature tests RFC feature matching against device parameters
func (c *Client) TestRFCFeature(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	resp, err := c.baseClient.Post(ctx, rfcFeatureTestPath, params)
	if err != nil {
		return nil, fmt.Errorf("test rfc feature: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode test response: %w", err)
	}

	return result, nil
}

// ExportRFCFeatures exports RFC features
func (c *Client) ExportRFCFeatures(ctx context.Context) ([]byte, error) {
	resp, err := c.baseClient.Get(ctx, rfcFeatureExportPath)
	if err != nil {
		return nil, fmt.Errorf("export rfc features: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

// ImportRFCFeatures imports RFC features
func (c *Client) ImportRFCFeatures(ctx context.Context, data []byte) error {
	resp, err := c.baseClient.Post(ctx, rfcFeatureImportPath, data)
	if err != nil {
		return fmt.Errorf("import rfc features: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// ==================== RFCFeatureRule Operations ====================

// ListRFCFeatureRules retrieves all RFC feature rules
func (c *Client) ListRFCFeatureRules(ctx context.Context) ([]*domain.RFCFeatureRule, error) {
	resp, err := c.baseClient.Get(ctx, rfcFeatureRulePath)
	if err != nil {
		return nil, fmt.Errorf("list rfc feature rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRules []*RFCFeatureRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRules); err != nil {
		return nil, fmt.Errorf("decode rfc feature rules response: %w", err)
	}

	domainRules := make([]*domain.RFCFeatureRule, len(xconfRules))
	for i, xr := range xconfRules {
		domainRules[i] = XConfRFCFeatureRuleToDomain(xr)
	}
	return domainRules, nil
}

// CreateRFCFeatureRule creates a new RFC feature rule
func (c *Client) CreateRFCFeatureRule(ctx context.Context, rule *domain.RFCFeatureRule) error {
	xconfRule := DomainRFCFeatureRuleToXConf(rule)

	// Debug logging to see the actual payload
	if debugPayload, err := json.MarshalIndent(xconfRule, "", "  "); err == nil {
		c.logger.Debug("creating rfc feature rule", "full_payload", string(debugPayload))
	}

	resp, err := c.baseClient.Post(ctx, rfcFeatureRulePath, xconfRule)
	if err != nil {
		return fmt.Errorf("create rfc feature rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetRFCFeatureRule retrieves a specific RFC feature rule by ID
func (c *Client) GetRFCFeatureRule(ctx context.Context, id string) (*domain.RFCFeatureRule, error) {
	path := fmt.Sprintf(rfcFeatureRuleByIDPath, id)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get rfc feature rule %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRule RFCFeatureRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRule); err != nil {
		return nil, fmt.Errorf("decode rfc feature rule response: %w", err)
	}

	return XConfRFCFeatureRuleToDomain(&xconfRule), nil
}

// UpdateRFCFeatureRule updates an existing RFC feature rule
func (c *Client) UpdateRFCFeatureRule(ctx context.Context, id string, rule *domain.RFCFeatureRule) error {
	xconfRule := DomainRFCFeatureRuleToXConf(rule)
	path := fmt.Sprintf(rfcFeatureRuleByIDPath, id)
	resp, err := c.baseClient.Put(ctx, path, xconfRule)
	if err != nil {
		return fmt.Errorf("update rfc feature rule %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteRFCFeatureRule deletes an RFC feature rule by ID
func (c *Client) DeleteRFCFeatureRule(ctx context.Context, id string) error {
	path := fmt.Sprintf(rfcFeatureRuleByIDPath, id)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("delete rfc feature rule %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// FilterRFCFeatureRules retrieves RFC feature rules matching filter criteria
func (c *Client) FilterRFCFeatureRules(ctx context.Context, filter map[string]interface{}) ([]*domain.RFCFeatureRule, error) {
	resp, err := c.baseClient.Post(ctx, rfcFeatureRuleFilterPath, filter)
	if err != nil {
		return nil, fmt.Errorf("filter rfc feature rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRules []*RFCFeatureRule
	if err := json.NewDecoder(resp.Body).Decode(&xconfRules); err != nil {
		return nil, fmt.Errorf("decode filter response: %w", err)
	}

	domainRules := make([]*domain.RFCFeatureRule, len(xconfRules))
	for i, xr := range xconfRules {
		domainRules[i] = XConfRFCFeatureRuleToDomain(xr)
	}
	return domainRules, nil
}

// BulkCreateRFCFeatureRules creates multiple RFC feature rules
func (c *Client) BulkCreateRFCFeatureRules(ctx context.Context, rules []*domain.RFCFeatureRule) error {
	xconfRules := make([]*RFCFeatureRule, len(rules))
	for i, r := range rules {
		xconfRules[i] = DomainRFCFeatureRuleToXConf(r)
	}

	resp, err := c.baseClient.Post(ctx, rfcFeatureRuleBulkPath, xconfRules)
	if err != nil {
		return fmt.Errorf("bulk create rfc feature rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// BulkUpdateRFCFeatureRules updates multiple RFC feature rules
func (c *Client) BulkUpdateRFCFeatureRules(ctx context.Context, rules []*domain.RFCFeatureRule) error {
	xconfRules := make([]*RFCFeatureRule, len(rules))
	for i, r := range rules {
		xconfRules[i] = DomainRFCFeatureRuleToXConf(r)
	}

	resp, err := c.baseClient.Put(ctx, rfcFeatureRuleBulkPath, xconfRules)
	if err != nil {
		return fmt.Errorf("bulk update rfc feature rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// TestRFCFeatureRule tests RFC feature rule matching against device parameters
func (c *Client) TestRFCFeatureRule(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	resp, err := c.baseClient.Post(ctx, rfcFeatureRuleTestPath, params)
	if err != nil {
		return nil, fmt.Errorf("test rfc feature rule: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode test response: %w", err)
	}

	return result, nil
}

// ExportRFCFeatureRules exports RFC feature rules
func (c *Client) ExportRFCFeatureRules(ctx context.Context) ([]byte, error) {
	resp, err := c.baseClient.Get(ctx, rfcFeatureRuleExportPath)
	if err != nil {
		return nil, fmt.Errorf("export rfc feature rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

// ImportRFCFeatureRules imports RFC feature rules
func (c *Client) ImportRFCFeatureRules(ctx context.Context, data []byte) error {
	resp, err := c.baseClient.Post(ctx, rfcFeatureRuleImportPath, data)
	if err != nil {
		return fmt.Errorf("import rfc feature rules: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
