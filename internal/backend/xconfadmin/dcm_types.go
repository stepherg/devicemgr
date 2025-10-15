package xconfadmin

// DCMFormula represents the XConfAdmin data structure for a DCM formula
type DCMFormula struct {
	ID                string                 `json:"id"`
	Name              string                 `json:"name"`
	Description       string                 `json:"description,omitempty"`
	Priority          int                    `json:"priority"`
	Percentage        int                    `json:"percentage"`
	RuleExpression    string                 `json:"ruleExpression,omitempty"`
	Condition         *Condition             `json:"condition,omitempty"`
	CompoundParts     []interface{}          `json:"compoundParts,omitempty"`
	Negated           bool                   `json:"negated,omitempty"`
	DeviceSettings    []string               `json:"deviceSettings,omitempty"`
	LogUploadSettings []string               `json:"logUploadSettings,omitempty"`
	UploadRepository  *UploadRepositoryRef   `json:"uploadRepository,omitempty"`
	EnvCondition      map[string]interface{} `json:"envCondition,omitempty"`
	Updated           int64                  `json:"updated,omitempty"`
	ApplicationType   string                 `json:"applicationType"`
}

// UploadRepositoryRef is a reference to an upload repository
type UploadRepositoryRef struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

// LogUploadSettings represents the XConfAdmin data structure for log upload settings
type LogUploadSettings struct {
	ID                  string          `json:"id"`
	Name                string          `json:"name"`
	UploadOnReboot      bool            `json:"uploadOnReboot"`
	NumberOfDays        int             `json:"numberOfDays"`
	AreSettingsActive   bool            `json:"areSettingsActive"`
	Schedule            *UploadSchedule `json:"schedule,omitempty"`
	LogFileIds          []string        `json:"logFileIds,omitempty"`
	LogFilesGroupID     string          `json:"logFilesGroupId,omitempty"`
	ModeToGetLogFiles   string          `json:"modeToGetLogFiles,omitempty"`
	UploadRepositoryID  string          `json:"uploadRepositoryId,omitempty"`
	ActiveDateTimeRange bool            `json:"activeDateTimeRange"`
	FromDateTime        string          `json:"fromDateTime,omitempty"`
	ToDateTime          string          `json:"toDateTime,omitempty"`
	Updated             int64           `json:"updated,omitempty"`
	ApplicationType     string          `json:"applicationType"`
}

// UploadSchedule represents the schedule configuration for log uploads
type UploadSchedule struct {
	Type                string `json:"type"`
	Expression          string `json:"expression"`
	TimeWindowMinutes   int    `json:"timeWindowMinutes,omitempty"`
	TimeZone            string `json:"timeZone,omitempty"`
	StartDate           string `json:"startDate,omitempty"`
	EndDate             string `json:"endDate,omitempty"`
	DurationMinutes     int    `json:"durationMinutes,omitempty"`
	ExpressionL1        string `json:"expressionL1,omitempty"`
	ExpressionL2        string `json:"expressionL2,omitempty"`
	ExpressionL3        string `json:"expressionL3,omitempty"`
	TimeWindowMinutesL1 int    `json:"timeWindowMinutesL1,omitempty"`
	TimeWindowMinutesL2 int    `json:"timeWindowMinutesL2,omitempty"`
	TimeWindowMinutesL3 int    `json:"timeWindowMinutesL3,omitempty"`
}

// UploadRepository represents the XConfAdmin data structure for an upload repository
type UploadRepository struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description,omitempty"`
	URL             string `json:"url"`
	Protocol        string `json:"protocol"`
	Updated         int64  `json:"updated,omitempty"`
	ApplicationType string `json:"applicationType"`
}

// DeviceSettings represents the XConfAdmin data structure for device settings
type DeviceSettings struct {
	ID                      string            `json:"id"`
	Name                    string            `json:"name"`
	Description             string            `json:"description,omitempty"`
	CheckOnReboot           bool              `json:"checkOnReboot"`
	ConfigurationServiceURL *ConfigServiceURL `json:"configurationServiceURL,omitempty"`
	SettingsAreActive       bool              `json:"settingsAreActive"`
	Schedule                *UploadSchedule   `json:"schedule,omitempty"`
	Updated                 int64             `json:"updated,omitempty"`
	ApplicationType         string            `json:"applicationType"`
}

// ConfigServiceURL represents configuration service URL settings
type ConfigServiceURL struct {
	URL  string `json:"url"`
	Name string `json:"name,omitempty"`
}
