package xconfadmin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/stepherg/devicemgr/internal/domain"
)

// DCM API paths
const (
	dcmFormulaPath       = "/xconfAdminService/dcm/formula"
	dcmFormulaByIDPath   = "/xconfAdminService/dcm/formula/%s"
	dcmFormulaFilterPath = "/xconfAdminService/dcm/formula/filtered"
	dcmFormulaBulkPath   = "/xconfAdminService/dcm/formula/entities"

	logUploadSettingsPath       = "/xconfAdminService/dcm/logUploadSettings"
	logUploadSettingsByIDPath   = "/xconfAdminService/dcm/logUploadSettings/%s"
	logUploadSettingsFilterPath = "/xconfAdminService/dcm/logUploadSettings/filtered"

	uploadRepositoryPath       = "/xconfAdminService/dcm/uploadRepository"
	uploadRepositoryByIDPath   = "/xconfAdminService/dcm/uploadRepository/%s"
	uploadRepositoryFilterPath = "/xconfAdminService/dcm/uploadRepository/filtered"

	deviceSettingsPath       = "/xconfAdminService/dcm/deviceSettings"
	deviceSettingsByIDPath   = "/xconfAdminService/dcm/deviceSettings/%s"
	deviceSettingsFilterPath = "/xconfAdminService/dcm/deviceSettings/filtered"
)

// ==================== DCMFormula Operations ====================

// ListDCMFormulas retrieves all DCM formulas
func (c *Client) ListDCMFormulas(ctx context.Context) ([]*domain.DCMFormula, error) {
	resp, err := c.baseClient.Get(ctx, dcmFormulaPath)
	if err != nil {
		return nil, fmt.Errorf("list dcm formulas: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfFormulas []*DCMFormula
	if err := json.NewDecoder(resp.Body).Decode(&xconfFormulas); err != nil {
		return nil, fmt.Errorf("decode dcm formulas response: %w", err)
	}

	domainFormulas := make([]*domain.DCMFormula, len(xconfFormulas))
	for i, xf := range xconfFormulas {
		domainFormulas[i] = XConfDCMFormulaToDomain(xf)
	}
	return domainFormulas, nil
}

// CreateDCMFormula creates a new DCM formula
func (c *Client) CreateDCMFormula(ctx context.Context, formula *domain.DCMFormula) error {
	xconfFormula := DomainDCMFormulaToXConf(formula)

	// Debug: Log the full payload being sent
	if payload, err := json.MarshalIndent(xconfFormula, "", "  "); err == nil {
		c.logger.Debug("creating dcm formula", "full_payload", string(payload))
	}

	resp, err := c.baseClient.Post(ctx, dcmFormulaPath, xconfFormula)
	if err != nil {
		return fmt.Errorf("create dcm formula: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		herr := &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
		c.logger.Error("failed to create dcm formula", "status", resp.StatusCode, "body", string(body))
		return herr
	}

	return nil
}

// GetDCMFormula retrieves a specific DCM formula by ID
func (c *Client) GetDCMFormula(ctx context.Context, id string) (*domain.DCMFormula, error) {
	path := fmt.Sprintf(dcmFormulaByIDPath, id)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get dcm formula %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfFormula DCMFormula
	if err := json.NewDecoder(resp.Body).Decode(&xconfFormula); err != nil {
		return nil, fmt.Errorf("decode dcm formula response: %w", err)
	}

	return XConfDCMFormulaToDomain(&xconfFormula), nil
}

// UpdateDCMFormula updates an existing DCM formula
func (c *Client) UpdateDCMFormula(ctx context.Context, id string, formula *domain.DCMFormula) error {
	xconfFormula := DomainDCMFormulaToXConf(formula)
	// XConf expects PUT to the base formula path (no ID in URL)
	path := dcmFormulaPath
	// DEBUG: Log the transformed payload for updates
	if payload, err := json.MarshalIndent(xconfFormula, "", "  "); err == nil {
		c.logger.Debug("updating dcm formula", "id", id, "payload", string(payload))
	}
	resp, err := c.baseClient.Put(ctx, path, xconfFormula)

	if err != nil {
		return fmt.Errorf("update dcm formula %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Error("update dcm formula failed", "id", id, "status", resp.StatusCode, "body", string(body))
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	return nil
}

// DeleteDCMFormula deletes a DCM formula by ID
func (c *Client) DeleteDCMFormula(ctx context.Context, id string) error {
	path := fmt.Sprintf(dcmFormulaByIDPath, id)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("delete dcm formula %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// FilterDCMFormulas retrieves DCM formulas matching filter criteria
func (c *Client) FilterDCMFormulas(ctx context.Context, filter map[string]interface{}) ([]*domain.DCMFormula, error) {
	resp, err := c.baseClient.Post(ctx, dcmFormulaFilterPath, filter)
	if err != nil {
		return nil, fmt.Errorf("filter dcm formulas: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfFormulas []*DCMFormula
	if err := json.NewDecoder(resp.Body).Decode(&xconfFormulas); err != nil {
		return nil, fmt.Errorf("decode filter response: %w", err)
	}

	domainFormulas := make([]*domain.DCMFormula, len(xconfFormulas))
	for i, xf := range xconfFormulas {
		domainFormulas[i] = XConfDCMFormulaToDomain(xf)
	}
	return domainFormulas, nil
}

// BulkCreateDCMFormulas creates multiple DCM formulas
func (c *Client) BulkCreateDCMFormulas(ctx context.Context, formulas []*domain.DCMFormula) error {
	xconfFormulas := make([]*DCMFormula, len(formulas))
	for i, f := range formulas {
		xconfFormulas[i] = DomainDCMFormulaToXConf(f)
	}
	// DEBUG: Log bulk payload
	if payload, err := json.MarshalIndent(xconfFormulas, "", "  "); err == nil {
		c.logger.Debug("bulk creating dcm formulas", "count", len(xconfFormulas), "payload", string(payload))
	}
	resp, err := c.baseClient.Post(ctx, dcmFormulaBulkPath, xconfFormulas)
	if err != nil {
		// Some upstreams close the connection on bulk endpoints; fallback to per-item create on EOF
		if errors.Is(err, io.EOF) || strings.Contains(err.Error(), "EOF") {
			c.logger.Warn("bulk create EOF, falling back to per-item creates", "count", len(xconfFormulas))
			var aggErrs []string
			// IMPORTANT: use the original domain formulas slice to preserve rule/condition
			for _, df := range formulas {
				if e := c.CreateDCMFormula(ctx, df); e != nil {
					aggErrs = append(aggErrs, e.Error())
				}
			}
			if len(aggErrs) > 0 {
				// Heuristic: treat aggregated per-item failures as a client error (400), so handlers
				// can avoid mapping this to 500. Upstream error strings already contain statuses.
				return &HTTPStatusError{StatusCode: http.StatusBadRequest, Body: strings.Join(aggErrs, "; ")}
			}
			return nil
		}
		return fmt.Errorf("bulk create dcm formulas: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	return nil
}

// BulkUpdateDCMFormulas updates multiple DCM formulas
func (c *Client) BulkUpdateDCMFormulas(ctx context.Context, formulas []*domain.DCMFormula) error {
	xconfFormulas := make([]*DCMFormula, len(formulas))
	for i, f := range formulas {
		xconfFormulas[i] = DomainDCMFormulaToXConf(f)
	}
	// DEBUG: Log bulk update payload
	if payload, err := json.MarshalIndent(xconfFormulas, "", "  "); err == nil {
		c.logger.Debug("bulk updating dcm formulas", "count", len(xconfFormulas), "payload", string(payload))
	}
	resp, err := c.baseClient.Put(ctx, dcmFormulaBulkPath, xconfFormulas)
	if err != nil {
		// Some upstreams close the connection on bulk endpoints; fallback to per-item update on EOF
		if errors.Is(err, io.EOF) || strings.Contains(err.Error(), "EOF") {
			c.logger.Warn("bulk update EOF, falling back to per-item updates", "count", len(xconfFormulas))
			var aggErrs []string
			// Use the original domain slice so that IDs and names are preserved
			for _, df := range formulas {
				if df == nil {
					continue
				}
				if strings.TrimSpace(df.ID) == "" {
					aggErrs = append(aggErrs, fmt.Sprintf("missing id for formula name=%s", df.Name))
					continue
				}
				if e := c.UpdateDCMFormula(ctx, df.ID, df); e != nil {
					aggErrs = append(aggErrs, e.Error())
				}
			}
			if len(aggErrs) > 0 {
				return &HTTPStatusError{StatusCode: http.StatusBadRequest, Body: strings.Join(aggErrs, "; ")}
			}
			return nil
		}
		return fmt.Errorf("bulk update dcm formulas: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	return nil
}

// ==================== LogUploadSettings Operations ====================

// ListLogUploadSettings retrieves all log upload settings
func (c *Client) ListLogUploadSettings(ctx context.Context) ([]*domain.LogUploadSettings, error) {
	resp, err := c.baseClient.Get(ctx, logUploadSettingsPath)
	if err != nil {
		return nil, fmt.Errorf("list log upload settings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfSettings []*LogUploadSettings
	if err := json.NewDecoder(resp.Body).Decode(&xconfSettings); err != nil {
		return nil, fmt.Errorf("decode log upload settings response: %w", err)
	}

	domainSettings := make([]*domain.LogUploadSettings, len(xconfSettings))
	for i, xs := range xconfSettings {
		domainSettings[i] = XConfLogUploadSettingsToDomain(xs)
	}
	return domainSettings, nil
}

// CreateLogUploadSettings creates new log upload settings
func (c *Client) CreateLogUploadSettings(ctx context.Context, settings *domain.LogUploadSettings) error {
	xconfSettings := DomainLogUploadSettingsToXConf(settings)

	// DEBUG: Log the transformed settings
	if payload, err := json.MarshalIndent(xconfSettings, "", "  "); err == nil {
		log.Printf("DEBUG: Creating log upload settings with payload: %s", string(payload))
	}

	resp, err := c.baseClient.Post(ctx, logUploadSettingsPath, xconfSettings)
	if err != nil {
		return fmt.Errorf("create log upload settings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetLogUploadSettings retrieves specific log upload settings by ID
func (c *Client) GetLogUploadSettings(ctx context.Context, id string) (*domain.LogUploadSettings, error) {
	path := fmt.Sprintf(logUploadSettingsByIDPath, id)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get log upload settings %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfSettings LogUploadSettings
	if err := json.NewDecoder(resp.Body).Decode(&xconfSettings); err != nil {
		return nil, fmt.Errorf("decode log upload settings response: %w", err)
	}

	return XConfLogUploadSettingsToDomain(&xconfSettings), nil
}

// UpdateLogUploadSettings updates existing log upload settings
func (c *Client) UpdateLogUploadSettings(ctx context.Context, id string, settings *domain.LogUploadSettings) error {
	xconfSettings := DomainLogUploadSettingsToXConf(settings)
	// Some upstreams expect PUT to the base path without ID. Try base first.
	path := logUploadSettingsPath
	resp, err := c.baseClient.Put(ctx, path, xconfSettings)
	if err != nil {
		return fmt.Errorf("update log upload settings %s: %w", id, err)
	}
	// If base path update is not allowed, fall back to ID-specific path
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotFound {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		pathWithID := fmt.Sprintf(logUploadSettingsByIDPath, id)
		resp2, err2 := c.baseClient.Put(ctx, pathWithID, xconfSettings)
		if err2 != nil {
			return fmt.Errorf("update log upload settings %s (fallback): %w", id, err2)
		}
		defer resp2.Body.Close()
		if resp2.StatusCode != http.StatusOK {
			body2, _ := io.ReadAll(resp2.Body)
			return &HTTPStatusError{StatusCode: resp2.StatusCode, Body: string(body2)}
		}
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}
	return nil
}

// DeleteLogUploadSettings deletes log upload settings by ID
func (c *Client) DeleteLogUploadSettings(ctx context.Context, id string) error {
	path := fmt.Sprintf(logUploadSettingsByIDPath, id)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("delete log upload settings %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// FilterLogUploadSettings retrieves log upload settings matching filter criteria
func (c *Client) FilterLogUploadSettings(ctx context.Context, filter map[string]interface{}) ([]*domain.LogUploadSettings, error) {
	resp, err := c.baseClient.Post(ctx, logUploadSettingsFilterPath, filter)
	if err != nil {
		return nil, fmt.Errorf("filter log upload settings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfSettings []*LogUploadSettings
	if err := json.NewDecoder(resp.Body).Decode(&xconfSettings); err != nil {
		return nil, fmt.Errorf("decode filter response: %w", err)
	}

	domainSettings := make([]*domain.LogUploadSettings, len(xconfSettings))
	for i, xs := range xconfSettings {
		domainSettings[i] = XConfLogUploadSettingsToDomain(xs)
	}
	return domainSettings, nil
}

// ==================== UploadRepository Operations ====================

// ListUploadRepositories retrieves all upload repositories
func (c *Client) ListUploadRepositories(ctx context.Context) ([]*domain.UploadRepository, error) {
	resp, err := c.baseClient.Get(ctx, uploadRepositoryPath)
	if err != nil {
		return nil, fmt.Errorf("list upload repositories: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRepos []*UploadRepository
	if err := json.NewDecoder(resp.Body).Decode(&xconfRepos); err != nil {
		return nil, fmt.Errorf("decode upload repositories response: %w", err)
	}

	domainRepos := make([]*domain.UploadRepository, len(xconfRepos))
	for i, xr := range xconfRepos {
		domainRepos[i] = XConfUploadRepositoryToDomain(xr)
	}
	return domainRepos, nil
}

// CreateUploadRepository creates a new upload repository
func (c *Client) CreateUploadRepository(ctx context.Context, repo *domain.UploadRepository) error {
	xconfRepo := DomainUploadRepositoryToXConf(repo)
	resp, err := c.baseClient.Post(ctx, uploadRepositoryPath, xconfRepo)
	if err != nil {
		return fmt.Errorf("create upload repository: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	return nil
}

// GetUploadRepository retrieves a specific upload repository by ID
func (c *Client) GetUploadRepository(ctx context.Context, id string) (*domain.UploadRepository, error) {
	path := fmt.Sprintf(uploadRepositoryByIDPath, id)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get upload repository %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRepo UploadRepository
	if err := json.NewDecoder(resp.Body).Decode(&xconfRepo); err != nil {
		return nil, fmt.Errorf("decode upload repository response: %w", err)
	}

	return XConfUploadRepositoryToDomain(&xconfRepo), nil
}

// UpdateUploadRepository updates an existing upload repository
func (c *Client) UpdateUploadRepository(ctx context.Context, id string, repo *domain.UploadRepository) error {
	xconfRepo := DomainUploadRepositoryToXConf(repo)
	// Some upstreams expect PUT to the base path without ID. Try base first.
	path := uploadRepositoryPath
	resp, err := c.baseClient.Put(ctx, path, xconfRepo)
	if err != nil {
		return fmt.Errorf("update upload repository %s: %w", id, err)
	}
	// If base path update is not allowed, fall back to ID-specific path
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotFound {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		pathWithID := fmt.Sprintf(uploadRepositoryByIDPath, id)
		resp2, err2 := c.baseClient.Put(ctx, pathWithID, xconfRepo)
		if err2 != nil {
			return fmt.Errorf("update upload repository %s (fallback): %w", id, err2)
		}
		defer resp2.Body.Close()
		if resp2.StatusCode != http.StatusOK {
			body2, _ := io.ReadAll(resp2.Body)
			return &HTTPStatusError{StatusCode: resp2.StatusCode, Body: string(body2)}
		}
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}
	return nil
}

// DeleteUploadRepository deletes an upload repository by ID
func (c *Client) DeleteUploadRepository(ctx context.Context, id string) error {
	path := fmt.Sprintf(uploadRepositoryByIDPath, id)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("delete upload repository %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// FilterUploadRepositories retrieves upload repositories matching filter criteria
func (c *Client) FilterUploadRepositories(ctx context.Context, filter map[string]interface{}) ([]*domain.UploadRepository, error) {
	resp, err := c.baseClient.Post(ctx, uploadRepositoryFilterPath, filter)
	if err != nil {
		return nil, fmt.Errorf("filter upload repositories: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfRepos []*UploadRepository
	if err := json.NewDecoder(resp.Body).Decode(&xconfRepos); err != nil {
		return nil, fmt.Errorf("decode filter response: %w", err)
	}

	domainRepos := make([]*domain.UploadRepository, len(xconfRepos))
	for i, xr := range xconfRepos {
		domainRepos[i] = XConfUploadRepositoryToDomain(xr)
	}
	return domainRepos, nil
}

// ==================== DeviceSettings Operations ====================

// ListDeviceSettings retrieves all device settings
func (c *Client) ListDeviceSettings(ctx context.Context) ([]*domain.DeviceSettings, error) {
	resp, err := c.baseClient.Get(ctx, deviceSettingsPath)
	if err != nil {
		return nil, fmt.Errorf("list device settings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfSettings []*DeviceSettings
	if err := json.NewDecoder(resp.Body).Decode(&xconfSettings); err != nil {
		return nil, fmt.Errorf("decode device settings response: %w", err)
	}

	domainSettings := make([]*domain.DeviceSettings, len(xconfSettings))
	for i, xs := range xconfSettings {
		domainSettings[i] = XConfDeviceSettingsToDomain(xs)
	}
	return domainSettings, nil
}

// CreateDeviceSettings creates new device settings
func (c *Client) CreateDeviceSettings(ctx context.Context, settings *domain.DeviceSettings) error {
	xconfSettings := DomainDeviceSettingsToXConf(settings)
	resp, err := c.baseClient.Post(ctx, deviceSettingsPath, xconfSettings)
	if err != nil {
		return fmt.Errorf("create device settings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	return nil
}

// GetDeviceSettings retrieves specific device settings by ID
func (c *Client) GetDeviceSettings(ctx context.Context, id string) (*domain.DeviceSettings, error) {
	path := fmt.Sprintf(deviceSettingsByIDPath, id)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get device settings %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfSettings DeviceSettings
	if err := json.NewDecoder(resp.Body).Decode(&xconfSettings); err != nil {
		return nil, fmt.Errorf("decode device settings response: %w", err)
	}

	return XConfDeviceSettingsToDomain(&xconfSettings), nil
}

// UpdateDeviceSettings updates existing device settings
func (c *Client) UpdateDeviceSettings(ctx context.Context, id string, settings *domain.DeviceSettings) error {
	xconfSettings := DomainDeviceSettingsToXConf(settings)
	// Some upstreams expect PUT to base path; try base first, then fallback to ID path
	path := deviceSettingsPath
	resp, err := c.baseClient.Put(ctx, path, xconfSettings)
	if err != nil {
		return fmt.Errorf("update device settings %s: %w", id, err)
	}
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotFound {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		pathWithID := fmt.Sprintf(deviceSettingsByIDPath, id)
		resp2, err2 := c.baseClient.Put(ctx, pathWithID, xconfSettings)
		if err2 != nil {
			return fmt.Errorf("update device settings %s (fallback): %w", id, err2)
		}
		defer resp2.Body.Close()
		if resp2.StatusCode != http.StatusOK {
			body2, _ := io.ReadAll(resp2.Body)
			return &HTTPStatusError{StatusCode: resp2.StatusCode, Body: string(body2)}
		}
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}
	return nil
}

// DeleteDeviceSettings deletes device settings by ID
func (c *Client) DeleteDeviceSettings(ctx context.Context, id string) error {
	path := fmt.Sprintf(deviceSettingsByIDPath, id)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("delete device settings %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// FilterDeviceSettings retrieves device settings matching filter criteria
func (c *Client) FilterDeviceSettings(ctx context.Context, filter map[string]interface{}) ([]*domain.DeviceSettings, error) {
	resp, err := c.baseClient.Post(ctx, deviceSettingsFilterPath, filter)
	if err != nil {
		return nil, fmt.Errorf("filter device settings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var xconfSettings []*DeviceSettings
	if err := json.NewDecoder(resp.Body).Decode(&xconfSettings); err != nil {
		return nil, fmt.Errorf("decode filter response: %w", err)
	}

	domainSettings := make([]*domain.DeviceSettings, len(xconfSettings))
	for i, xs := range xconfSettings {
		domainSettings[i] = XConfDeviceSettingsToDomain(xs)
	}
	return domainSettings, nil
}
