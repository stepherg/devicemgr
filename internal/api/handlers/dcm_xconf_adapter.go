package handlers

import (
	"context"

	"github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/domain"
)

// DCMFormulaClient defines the interface for DCM formula operations
type DCMFormulaClient interface {
	ListDCMFormulas(ctx context.Context) ([]*domain.DCMFormula, error)
	CreateDCMFormula(ctx context.Context, formula *domain.DCMFormula) error
	GetDCMFormula(ctx context.Context, id string) (*domain.DCMFormula, error)
	UpdateDCMFormula(ctx context.Context, id string, formula *domain.DCMFormula) error
	DeleteDCMFormula(ctx context.Context, id string) error
	FilterDCMFormulas(ctx context.Context, filter map[string]interface{}) ([]*domain.DCMFormula, error)
	BulkCreateDCMFormulas(ctx context.Context, formulas []*domain.DCMFormula) error
	BulkUpdateDCMFormulas(ctx context.Context, formulas []*domain.DCMFormula) error
}

// LogUploadSettingsClient defines the interface for log upload settings operations
type LogUploadSettingsClient interface {
	ListLogUploadSettings(ctx context.Context) ([]*domain.LogUploadSettings, error)
	CreateLogUploadSettings(ctx context.Context, settings *domain.LogUploadSettings) error
	GetLogUploadSettings(ctx context.Context, id string) (*domain.LogUploadSettings, error)
	UpdateLogUploadSettings(ctx context.Context, id string, settings *domain.LogUploadSettings) error
	DeleteLogUploadSettings(ctx context.Context, id string) error
	FilterLogUploadSettings(ctx context.Context, filter map[string]interface{}) ([]*domain.LogUploadSettings, error)
}

// UploadRepositoryClient defines the interface for upload repository operations
type UploadRepositoryClient interface {
	ListUploadRepositories(ctx context.Context) ([]*domain.UploadRepository, error)
	CreateUploadRepository(ctx context.Context, repo *domain.UploadRepository) error
	GetUploadRepository(ctx context.Context, id string) (*domain.UploadRepository, error)
	UpdateUploadRepository(ctx context.Context, id string, repo *domain.UploadRepository) error
	DeleteUploadRepository(ctx context.Context, id string) error
	FilterUploadRepositories(ctx context.Context, filter map[string]interface{}) ([]*domain.UploadRepository, error)
}

// DeviceSettingsClient defines the interface for device settings operations
type DeviceSettingsClient interface {
	ListDeviceSettings(ctx context.Context) ([]*domain.DeviceSettings, error)
	CreateDeviceSettings(ctx context.Context, settings *domain.DeviceSettings) error
	GetDeviceSettings(ctx context.Context, id string) (*domain.DeviceSettings, error)
	UpdateDeviceSettings(ctx context.Context, id string, settings *domain.DeviceSettings) error
	DeleteDeviceSettings(ctx context.Context, id string) error
	FilterDeviceSettings(ctx context.Context, filter map[string]interface{}) ([]*domain.DeviceSettings, error)
}

// XConfDCMFormulaClient is an adapter that implements DCMFormulaClient using XConfAdmin backend
type XConfDCMFormulaClient struct {
	client *xconfadmin.Client
}

// NewXConfDCMFormulaClient creates a new DCM formula client adapter
func NewXConfDCMFormulaClient(client *xconfadmin.Client) *XConfDCMFormulaClient {
	return &XConfDCMFormulaClient{client: client}
}

func (a *XConfDCMFormulaClient) ListDCMFormulas(ctx context.Context) ([]*domain.DCMFormula, error) {
	return a.client.ListDCMFormulas(ctx)
}

func (a *XConfDCMFormulaClient) CreateDCMFormula(ctx context.Context, formula *domain.DCMFormula) error {
	return a.client.CreateDCMFormula(ctx, formula)
}

func (a *XConfDCMFormulaClient) GetDCMFormula(ctx context.Context, id string) (*domain.DCMFormula, error) {
	return a.client.GetDCMFormula(ctx, id)
}

func (a *XConfDCMFormulaClient) UpdateDCMFormula(ctx context.Context, id string, formula *domain.DCMFormula) error {
	return a.client.UpdateDCMFormula(ctx, id, formula)
}

func (a *XConfDCMFormulaClient) DeleteDCMFormula(ctx context.Context, id string) error {
	return a.client.DeleteDCMFormula(ctx, id)
}

func (a *XConfDCMFormulaClient) FilterDCMFormulas(ctx context.Context, filter map[string]interface{}) ([]*domain.DCMFormula, error) {
	return a.client.FilterDCMFormulas(ctx, filter)
}

func (a *XConfDCMFormulaClient) BulkCreateDCMFormulas(ctx context.Context, formulas []*domain.DCMFormula) error {
	return a.client.BulkCreateDCMFormulas(ctx, formulas)
}

func (a *XConfDCMFormulaClient) BulkUpdateDCMFormulas(ctx context.Context, formulas []*domain.DCMFormula) error {
	return a.client.BulkUpdateDCMFormulas(ctx, formulas)
}

// XConfLogUploadSettingsClient is an adapter that implements LogUploadSettingsClient using XConfAdmin backend
type XConfLogUploadSettingsClient struct {
	client *xconfadmin.Client
}

// NewXConfLogUploadSettingsClient creates a new log upload settings client adapter
func NewXConfLogUploadSettingsClient(client *xconfadmin.Client) *XConfLogUploadSettingsClient {
	return &XConfLogUploadSettingsClient{client: client}
}

func (a *XConfLogUploadSettingsClient) ListLogUploadSettings(ctx context.Context) ([]*domain.LogUploadSettings, error) {
	return a.client.ListLogUploadSettings(ctx)
}

func (a *XConfLogUploadSettingsClient) CreateLogUploadSettings(ctx context.Context, settings *domain.LogUploadSettings) error {
	return a.client.CreateLogUploadSettings(ctx, settings)
}

func (a *XConfLogUploadSettingsClient) GetLogUploadSettings(ctx context.Context, id string) (*domain.LogUploadSettings, error) {
	return a.client.GetLogUploadSettings(ctx, id)
}

func (a *XConfLogUploadSettingsClient) UpdateLogUploadSettings(ctx context.Context, id string, settings *domain.LogUploadSettings) error {
	return a.client.UpdateLogUploadSettings(ctx, id, settings)
}

func (a *XConfLogUploadSettingsClient) DeleteLogUploadSettings(ctx context.Context, id string) error {
	return a.client.DeleteLogUploadSettings(ctx, id)
}

func (a *XConfLogUploadSettingsClient) FilterLogUploadSettings(ctx context.Context, filter map[string]interface{}) ([]*domain.LogUploadSettings, error) {
	return a.client.FilterLogUploadSettings(ctx, filter)
}

// XConfUploadRepositoryClient is an adapter that implements UploadRepositoryClient using XConfAdmin backend
type XConfUploadRepositoryClient struct {
	client *xconfadmin.Client
}

// NewXConfUploadRepositoryClient creates a new upload repository client adapter
func NewXConfUploadRepositoryClient(client *xconfadmin.Client) *XConfUploadRepositoryClient {
	return &XConfUploadRepositoryClient{client: client}
}

func (a *XConfUploadRepositoryClient) ListUploadRepositories(ctx context.Context) ([]*domain.UploadRepository, error) {
	return a.client.ListUploadRepositories(ctx)
}

func (a *XConfUploadRepositoryClient) CreateUploadRepository(ctx context.Context, repo *domain.UploadRepository) error {
	return a.client.CreateUploadRepository(ctx, repo)
}

func (a *XConfUploadRepositoryClient) GetUploadRepository(ctx context.Context, id string) (*domain.UploadRepository, error) {
	return a.client.GetUploadRepository(ctx, id)
}

func (a *XConfUploadRepositoryClient) UpdateUploadRepository(ctx context.Context, id string, repo *domain.UploadRepository) error {
	return a.client.UpdateUploadRepository(ctx, id, repo)
}

func (a *XConfUploadRepositoryClient) DeleteUploadRepository(ctx context.Context, id string) error {
	return a.client.DeleteUploadRepository(ctx, id)
}

func (a *XConfUploadRepositoryClient) FilterUploadRepositories(ctx context.Context, filter map[string]interface{}) ([]*domain.UploadRepository, error) {
	return a.client.FilterUploadRepositories(ctx, filter)
}

// XConfDeviceSettingsClient is an adapter that implements DeviceSettingsClient using XConfAdmin backend
type XConfDeviceSettingsClient struct {
	client *xconfadmin.Client
}

// NewXConfDeviceSettingsClient creates a new device settings client adapter
func NewXConfDeviceSettingsClient(client *xconfadmin.Client) *XConfDeviceSettingsClient {
	return &XConfDeviceSettingsClient{client: client}
}

func (a *XConfDeviceSettingsClient) ListDeviceSettings(ctx context.Context) ([]*domain.DeviceSettings, error) {
	return a.client.ListDeviceSettings(ctx)
}

func (a *XConfDeviceSettingsClient) CreateDeviceSettings(ctx context.Context, settings *domain.DeviceSettings) error {
	return a.client.CreateDeviceSettings(ctx, settings)
}

func (a *XConfDeviceSettingsClient) GetDeviceSettings(ctx context.Context, id string) (*domain.DeviceSettings, error) {
	return a.client.GetDeviceSettings(ctx, id)
}

func (a *XConfDeviceSettingsClient) UpdateDeviceSettings(ctx context.Context, id string, settings *domain.DeviceSettings) error {
	return a.client.UpdateDeviceSettings(ctx, id, settings)
}

func (a *XConfDeviceSettingsClient) DeleteDeviceSettings(ctx context.Context, id string) error {
	return a.client.DeleteDeviceSettings(ctx, id)
}

func (a *XConfDeviceSettingsClient) FilterDeviceSettings(ctx context.Context, filter map[string]interface{}) ([]*domain.DeviceSettings, error) {
	return a.client.FilterDeviceSettings(ctx, filter)
}
