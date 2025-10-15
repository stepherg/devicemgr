package xconfadmin

import "time"

// RFCFeature represents the XConfAdmin data structure for an RFC (Remote Feature Control) feature
type RFCFeature struct {
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	FeatureName        string                 `json:"featureName"`
	EffectiveImmediate bool                   `json:"effectiveImmediate"`
	Enable             bool                   `json:"enable"`
	ConfigData         map[string]interface{} `json:"configData,omitempty"`
	ApplicationType    string                 `json:"applicationType,omitempty"`
	Updated            time.Time              `json:"updated,omitempty"`
}

// RFCFeatureRule represents the XConfAdmin data structure for an RFC feature rule
type RFCFeatureRule struct {
	ID              string                 `json:"id"`
	Name            string                 `json:"name"`
	Priority        int                    `json:"priority"`
	Rule            map[string]interface{} `json:"rule,omitempty"`
	FeatureIDs      []string               `json:"featureIds,omitempty"` // XConf uses "featureIds"
	ApplicationType string                 `json:"applicationType,omitempty"`
	Updated         time.Time              `json:"updated,omitempty"`
}
