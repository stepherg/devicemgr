package xconfadmin

import (
	"context"

	"github.com/stepherg/devicemgr/internal/domain"
)

// RFCFeatureClient defines operations for RFC features
type RFCFeatureClient interface {
	ListRFCFeatures(ctx context.Context) ([]*domain.RFCFeature, error)
	CreateRFCFeature(ctx context.Context, feature *domain.RFCFeature) error
	GetRFCFeature(ctx context.Context, id string) (*domain.RFCFeature, error)
	UpdateRFCFeature(ctx context.Context, id string, feature *domain.RFCFeature) error
	DeleteRFCFeature(ctx context.Context, id string) error
	FilterRFCFeatures(ctx context.Context, filter map[string]interface{}) ([]*domain.RFCFeature, error)
	BulkCreateRFCFeatures(ctx context.Context, features []*domain.RFCFeature) error
	BulkUpdateRFCFeatures(ctx context.Context, features []*domain.RFCFeature) error
	TestRFCFeature(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error)
	ExportRFCFeatures(ctx context.Context) ([]byte, error)
	ImportRFCFeatures(ctx context.Context, data []byte) error
}

// RFCFeatureRuleClient defines operations for RFC feature rules
type RFCFeatureRuleClient interface {
	ListRFCFeatureRules(ctx context.Context) ([]*domain.RFCFeatureRule, error)
	CreateRFCFeatureRule(ctx context.Context, rule *domain.RFCFeatureRule) error
	GetRFCFeatureRule(ctx context.Context, id string) (*domain.RFCFeatureRule, error)
	UpdateRFCFeatureRule(ctx context.Context, id string, rule *domain.RFCFeatureRule) error
	DeleteRFCFeatureRule(ctx context.Context, id string) error
	FilterRFCFeatureRules(ctx context.Context, filter map[string]interface{}) ([]*domain.RFCFeatureRule, error)
	BulkCreateRFCFeatureRules(ctx context.Context, rules []*domain.RFCFeatureRule) error
	BulkUpdateRFCFeatureRules(ctx context.Context, rules []*domain.RFCFeatureRule) error
	TestRFCFeatureRule(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error)
	ExportRFCFeatureRules(ctx context.Context) ([]byte, error)
	ImportRFCFeatureRules(ctx context.Context, data []byte) error
}

// XConfRFCFeatureClient implements RFCFeatureClient using XConfAdmin backend
type XConfRFCFeatureClient struct {
	client *Client
}

// NewXConfRFCFeatureClient creates a new XConfRFCFeatureClient
func NewXConfRFCFeatureClient(client *Client) *XConfRFCFeatureClient {
	return &XConfRFCFeatureClient{client: client}
}

func (a *XConfRFCFeatureClient) ListRFCFeatures(ctx context.Context) ([]*domain.RFCFeature, error) {
	return a.client.ListRFCFeatures(ctx)
}

func (a *XConfRFCFeatureClient) CreateRFCFeature(ctx context.Context, feature *domain.RFCFeature) error {
	return a.client.CreateRFCFeature(ctx, feature)
}

func (a *XConfRFCFeatureClient) GetRFCFeature(ctx context.Context, id string) (*domain.RFCFeature, error) {
	return a.client.GetRFCFeature(ctx, id)
}

func (a *XConfRFCFeatureClient) UpdateRFCFeature(ctx context.Context, id string, feature *domain.RFCFeature) error {
	return a.client.UpdateRFCFeature(ctx, id, feature)
}

func (a *XConfRFCFeatureClient) DeleteRFCFeature(ctx context.Context, id string) error {
	return a.client.DeleteRFCFeature(ctx, id)
}

func (a *XConfRFCFeatureClient) FilterRFCFeatures(ctx context.Context, filter map[string]interface{}) ([]*domain.RFCFeature, error) {
	return a.client.FilterRFCFeatures(ctx, filter)
}

func (a *XConfRFCFeatureClient) BulkCreateRFCFeatures(ctx context.Context, features []*domain.RFCFeature) error {
	return a.client.BulkCreateRFCFeatures(ctx, features)
}

func (a *XConfRFCFeatureClient) BulkUpdateRFCFeatures(ctx context.Context, features []*domain.RFCFeature) error {
	return a.client.BulkUpdateRFCFeatures(ctx, features)
}

func (a *XConfRFCFeatureClient) TestRFCFeature(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	return a.client.TestRFCFeature(ctx, params)
}

func (a *XConfRFCFeatureClient) ExportRFCFeatures(ctx context.Context) ([]byte, error) {
	return a.client.ExportRFCFeatures(ctx)
}

func (a *XConfRFCFeatureClient) ImportRFCFeatures(ctx context.Context, data []byte) error {
	return a.client.ImportRFCFeatures(ctx, data)
}

// XConfRFCFeatureRuleClient implements RFCFeatureRuleClient using XConfAdmin backend
type XConfRFCFeatureRuleClient struct {
	client *Client
}

// NewXConfRFCFeatureRuleClient creates a new XConfRFCFeatureRuleClient
func NewXConfRFCFeatureRuleClient(client *Client) *XConfRFCFeatureRuleClient {
	return &XConfRFCFeatureRuleClient{client: client}
}

func (a *XConfRFCFeatureRuleClient) ListRFCFeatureRules(ctx context.Context) ([]*domain.RFCFeatureRule, error) {
	return a.client.ListRFCFeatureRules(ctx)
}

func (a *XConfRFCFeatureRuleClient) CreateRFCFeatureRule(ctx context.Context, rule *domain.RFCFeatureRule) error {
	return a.client.CreateRFCFeatureRule(ctx, rule)
}

func (a *XConfRFCFeatureRuleClient) GetRFCFeatureRule(ctx context.Context, id string) (*domain.RFCFeatureRule, error) {
	return a.client.GetRFCFeatureRule(ctx, id)
}

func (a *XConfRFCFeatureRuleClient) UpdateRFCFeatureRule(ctx context.Context, id string, rule *domain.RFCFeatureRule) error {
	return a.client.UpdateRFCFeatureRule(ctx, id, rule)
}

func (a *XConfRFCFeatureRuleClient) DeleteRFCFeatureRule(ctx context.Context, id string) error {
	return a.client.DeleteRFCFeatureRule(ctx, id)
}

func (a *XConfRFCFeatureRuleClient) FilterRFCFeatureRules(ctx context.Context, filter map[string]interface{}) ([]*domain.RFCFeatureRule, error) {
	return a.client.FilterRFCFeatureRules(ctx, filter)
}

func (a *XConfRFCFeatureRuleClient) BulkCreateRFCFeatureRules(ctx context.Context, rules []*domain.RFCFeatureRule) error {
	return a.client.BulkCreateRFCFeatureRules(ctx, rules)
}

func (a *XConfRFCFeatureRuleClient) BulkUpdateRFCFeatureRules(ctx context.Context, rules []*domain.RFCFeatureRule) error {
	return a.client.BulkUpdateRFCFeatureRules(ctx, rules)
}

func (a *XConfRFCFeatureRuleClient) TestRFCFeatureRule(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	return a.client.TestRFCFeatureRule(ctx, params)
}

func (a *XConfRFCFeatureRuleClient) ExportRFCFeatureRules(ctx context.Context) ([]byte, error) {
	return a.client.ExportRFCFeatureRules(ctx)
}

func (a *XConfRFCFeatureRuleClient) ImportRFCFeatureRules(ctx context.Context, data []byte) error {
	return a.client.ImportRFCFeatureRules(ctx, data)
}
