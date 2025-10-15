package xconfadmin

import "github.com/stepherg/devicemgr/internal/domain"

// DomainRFCFeatureToXConf transforms a domain RFCFeature to XConfAdmin format
func DomainRFCFeatureToXConf(d *domain.RFCFeature) *RFCFeature {
	if d == nil {
		return nil
	}

	return &RFCFeature{
		ID:                 d.ID,
		Name:               d.Name,
		FeatureName:        d.FeatureName,
		EffectiveImmediate: d.EffectiveImmediate,
		Enable:             d.Enable,
		ConfigData:         d.ConfigData,
		ApplicationType:    d.ApplicationType,
		Updated:            d.UpdatedAt,
	}
}

// XConfRFCFeatureToDomain transforms an XConfAdmin RFCFeature to domain format
func XConfRFCFeatureToDomain(x *RFCFeature) *domain.RFCFeature {
	if x == nil {
		return nil
	}

	return &domain.RFCFeature{
		ID:                 x.ID,
		Name:               x.Name,
		FeatureName:        x.FeatureName,
		EffectiveImmediate: x.EffectiveImmediate,
		Enable:             x.Enable,
		ConfigData:         x.ConfigData,
		ApplicationType:    x.ApplicationType,
		UpdatedAt:          x.Updated,
	}
}

// DomainRFCFeatureRuleToXConf transforms a domain RFCFeatureRule to XConfAdmin format
func DomainRFCFeatureRuleToXConf(d *domain.RFCFeatureRule) *RFCFeatureRule {
	if d == nil {
		return nil
	}

	return &RFCFeatureRule{
		ID:              d.ID,
		Name:            d.Name,
		Priority:        d.Priority,
		Rule:            d.Rule,
		FeatureIDs:      d.FeatureIDs,
		ApplicationType: d.ApplicationType,
		Updated:         d.UpdatedAt,
	}
}

// XConfRFCFeatureRuleToDomain transforms an XConfAdmin RFCFeatureRule to domain format
func XConfRFCFeatureRuleToDomain(x *RFCFeatureRule) *domain.RFCFeatureRule {
	if x == nil {
		return nil
	}

	return &domain.RFCFeatureRule{
		ID:              x.ID,
		Name:            x.Name,
		Priority:        x.Priority,
		Rule:            x.Rule,
		FeatureIDs:      x.FeatureIDs,
		ApplicationType: x.ApplicationType,
		UpdatedAt:       x.Updated,
	}
}
