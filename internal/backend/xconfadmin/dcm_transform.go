package xconfadmin

import (
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
)

// DomainDCMFormulaToXConf transforms a domain DCMFormula to XConfAdmin format
func DomainDCMFormulaToXConf(d *domain.DCMFormula) *DCMFormula {
	if d == nil {
		return nil
	}

	var uploadRepo *UploadRepositoryRef
	if d.UploadRepository != nil {
		uploadRepo = &UploadRepositoryRef{
			ID:   d.UploadRepository.ID,
			Name: d.UploadRepository.Name,
		}
	}

	var updated int64
	if !d.UpdatedAt.IsZero() {
		updated = d.UpdatedAt.UnixMilli()
	}

	// Handle condition - convert from map to structured type
	var condition *Condition
	if d.Condition != nil {
		condition = mapToCondition(d.Condition)
	}

	// Handle compound parts
	compoundParts := d.CompoundParts
	if compoundParts == nil {
		compoundParts = []interface{}{}
	}

	return &DCMFormula{
		ID:                d.ID,
		Name:              d.Name,
		Description:       d.Description,
		Priority:          d.Priority,
		Percentage:        d.Percentage,
		RuleExpression:    d.RuleExpression,
		Condition:         condition,
		CompoundParts:     compoundParts,
		Negated:           d.Negated,
		DeviceSettings:    d.DeviceSettings,
		LogUploadSettings: d.LogUploadSettings,
		UploadRepository:  uploadRepo,
		EnvCondition:      d.EnvCondition,
		Updated:           updated,
		ApplicationType:   "stb",
	}
}

// mapToCondition converts a map to a Condition struct
func mapToCondition(m map[string]interface{}) *Condition {
	if m == nil {
		return nil
	}

	cond := &Condition{}

	// Extract freeArg
	if freeArgMap, ok := m["freeArg"].(map[string]interface{}); ok {
		cond.FreeArg = &FreeArg{}
		if t, ok := freeArgMap["type"].(string); ok {
			cond.FreeArg.Type = t
		}
		if n, ok := freeArgMap["name"].(string); ok {
			cond.FreeArg.Name = n
		}
	}

	// Extract operation
	if op, ok := m["operation"].(string); ok {
		cond.Operation = op
	}

	// Extract fixedArg
	if fixedArgMap, ok := m["fixedArg"].(map[string]interface{}); ok {
		cond.FixedArg = &FixedArg{}
		if beanMap, ok := fixedArgMap["bean"].(map[string]interface{}); ok {
			cond.FixedArg.Bean = &FixedArgBean{}
			if valueMap, ok := beanMap["value"].(map[string]interface{}); ok {
				cond.FixedArg.Bean.Value = valueMap
			}
		}
	}

	return cond
}

// XConfDCMFormulaToDomain transforms an XConfAdmin DCMFormula to domain format
func XConfDCMFormulaToDomain(x *DCMFormula) *domain.DCMFormula {
	if x == nil {
		return nil
	}

	var uploadRepo *domain.UploadRepositoryRef
	if x.UploadRepository != nil {
		uploadRepo = &domain.UploadRepositoryRef{
			ID:   x.UploadRepository.ID,
			Name: x.UploadRepository.Name,
		}
	}

	var updatedAt time.Time
	if x.Updated > 0 {
		updatedAt = time.UnixMilli(x.Updated)
	}

	return &domain.DCMFormula{
		ID:                x.ID,
		Name:              x.Name,
		Description:       x.Description,
		Priority:          x.Priority,
		Percentage:        x.Percentage,
		RuleExpression:    x.RuleExpression,
		DeviceSettings:    x.DeviceSettings,
		LogUploadSettings: x.LogUploadSettings,
		UploadRepository:  uploadRepo,
		EnvCondition:      x.EnvCondition,
		UpdatedAt:         updatedAt,
	}
}

// DomainLogUploadSettingsToXConf transforms a domain LogUploadSettings to XConfAdmin format
func DomainLogUploadSettingsToXConf(d *domain.LogUploadSettings) *LogUploadSettings {
	if d == nil {
		return nil
	}

	var schedule *UploadSchedule
	if d.UploadSchedule != nil {
		schedule = &UploadSchedule{
			Type:              d.UploadSchedule.Type,
			Expression:        d.UploadSchedule.Expression,
			TimeWindowMinutes: d.UploadSchedule.TimeWindowMinutes,
			TimeZone:          "UTC", // XConf requires TimeZone to be set
			StartDate:         d.UploadSchedule.StartTime,
			EndDate:           d.UploadSchedule.EndTime,
		}
	}

	var updated int64
	if !d.UpdatedAt.IsZero() {
		updated = d.UpdatedAt.UnixMilli()
	}

	// Map UploadRepository to UploadRepositoryID
	var repoID string
	if d.UploadRepository != nil {
		repoID = d.UploadRepository.ID
	}

	// Map LogFiles to LogFileIds
	logFileIds := d.LogFiles
	if logFileIds == nil {
		logFileIds = []string{}
	}

	return &LogUploadSettings{
		ID:                 d.ID,
		Name:               d.Name,
		Schedule:           schedule,
		LogFileIds:         logFileIds,
		ModeToGetLogFiles:  d.ModeToGetLogFiles,
		UploadRepositoryID: repoID,
		Updated:            updated,
		ApplicationType:    "stb", // Default application type (lowercase required by XConf)
	}
}

// XConfLogUploadSettingsToDomain transforms an XConfAdmin LogUploadSettings to domain format
func XConfLogUploadSettingsToDomain(x *LogUploadSettings) *domain.LogUploadSettings {
	if x == nil {
		return nil
	}

	var schedule *domain.UploadSchedule
	if x.Schedule != nil {
		schedule = &domain.UploadSchedule{
			Type:              x.Schedule.Type,
			Expression:        x.Schedule.Expression,
			TimeWindowMinutes: x.Schedule.TimeWindowMinutes,
			StartTime:         x.Schedule.StartDate,
			EndTime:           x.Schedule.EndDate,
		}
	}

	var updatedAt time.Time
	if x.Updated > 0 {
		updatedAt = time.UnixMilli(x.Updated)
	}

	// Map UploadRepositoryID to UploadRepository reference
	var uploadRepo *domain.UploadRepositoryRef
	if x.UploadRepositoryID != "" {
		uploadRepo = &domain.UploadRepositoryRef{
			ID: x.UploadRepositoryID,
		}
	}

	return &domain.LogUploadSettings{
		ID:                x.ID,
		Name:              x.Name,
		UploadSchedule:    schedule,
		UploadRepository:  uploadRepo,
		LogFiles:          x.LogFileIds,
		ModeToGetLogFiles: x.ModeToGetLogFiles,
		UpdatedAt:         updatedAt,
	}
}

// DomainUploadRepositoryToXConf transforms a domain UploadRepository to XConfAdmin format
func DomainUploadRepositoryToXConf(d *domain.UploadRepository) *UploadRepository {
	if d == nil {
		return nil
	}

	var updated int64
	if !d.UpdatedAt.IsZero() {
		updated = d.UpdatedAt.UnixMilli()
	}

	return &UploadRepository{
		ID:              d.ID,
		Name:            d.Name,
		Description:     d.Description,
		URL:             d.URL,
		Protocol:        d.Protocol,
		Updated:         updated,
		ApplicationType: "stb",
	}
}

// XConfUploadRepositoryToDomain transforms an XConfAdmin UploadRepository to domain format
func XConfUploadRepositoryToDomain(x *UploadRepository) *domain.UploadRepository {
	if x == nil {
		return nil
	}

	var updatedAt time.Time
	if x.Updated > 0 {
		updatedAt = time.UnixMilli(x.Updated)
	}

	return &domain.UploadRepository{
		ID:          x.ID,
		Name:        x.Name,
		Description: x.Description,
		URL:         x.URL,
		Protocol:    x.Protocol,
		UpdatedAt:   updatedAt,
	}
}

// DomainDeviceSettingsToXConf transforms a domain DeviceSettings to XConfAdmin format
func DomainDeviceSettingsToXConf(d *domain.DeviceSettings) *DeviceSettings {
	if d == nil {
		return nil
	}

	var schedule *UploadSchedule
	// Attempt to map schedule from generic properties if provided under key 'schedule'
	if d.Properties != nil {
		if raw, ok := d.Properties["schedule"].(map[string]interface{}); ok {
			us := &UploadSchedule{}
			if v, ok := raw["type"].(string); ok {
				us.Type = v
			}
			if v, ok := raw["expression"].(string); ok {
				us.Expression = v
			}
			if v, ok := raw["timeWindowMinutes"].(float64); ok {
				us.TimeWindowMinutes = int(v)
			}
			if v, ok := raw["timeZone"].(string); ok {
				us.TimeZone = v
			} else {
				us.TimeZone = "UTC"
			}
			if v, ok := raw["startDate"].(string); ok {
				us.StartDate = v
			}
			if v, ok := raw["endDate"].(string); ok {
				us.EndDate = v
			}
			// Only set if at least one meaningful field is present
			if us.Type != "" || us.Expression != "" || us.TimeWindowMinutes != 0 {
				schedule = us
			}
		}
	}

	var updated int64
	if !d.UpdatedAt.IsZero() {
		updated = d.UpdatedAt.UnixMilli()
	}

	return &DeviceSettings{
		ID:              d.ID,
		Name:            d.Name,
		Description:     d.Description,
		CheckOnReboot:   d.CheckOnReboot,
		Schedule:        schedule,
		Updated:         updated,
		ApplicationType: "stb",
	}
}

// XConfDeviceSettingsToDomain transforms an XConfAdmin DeviceSettings to domain format
func XConfDeviceSettingsToDomain(x *DeviceSettings) *domain.DeviceSettings {
	if x == nil {
		return nil
	}

	var updatedAt time.Time
	if x.Updated > 0 {
		updatedAt = time.UnixMilli(x.Updated)
	}

	// Note: XConf has Schedule but domain doesn't, so we skip it
	// XConf doesn't have SettingProfiles but domain does, so we initialize empty

	return &domain.DeviceSettings{
		ID:              x.ID,
		Name:            x.Name,
		Description:     x.Description,
		CheckOnReboot:   x.CheckOnReboot,
		SettingProfiles: []domain.SettingProfile{},
		UpdatedAt:       updatedAt,
	}
}
