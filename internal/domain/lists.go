package domain

import "time"

// MacList represents a MAC address namespaced list
type MacList struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	MacAddresses    []string       `json:"mac_addresses"`
	ApplicationType string         `json:"application_type,omitempty"`
	Properties      map[string]any `json:"properties,omitempty"`
	UpdatedAt       time.Time      `json:"updated_at,omitempty"`
}

// IPAddressGroup represents a group of IP addresses or ranges
type IPAddressGroup struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	IPs             []string       `json:"ips"`
	ApplicationType string         `json:"application_type,omitempty"`
	Properties      map[string]any `json:"properties,omitempty"`
	UpdatedAt       time.Time      `json:"updated_at,omitempty"`
}

// ListDataChangeRequest is used to add/remove entries from a list
type ListDataChangeRequest struct {
	Entries []string `json:"entries"`
}
