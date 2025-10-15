package xconfadmin

// XConf MAC list structure (nsList)
type MacList struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	MacParts        []string `json:"macList"`
	ApplicationType string   `json:"applicationType"`
	Updated         int64    `json:"updated,omitempty"`
}

// XConf IP address group structure
type IPAddressGroup struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	IPs             []string `json:"ipAddresses"`
	ApplicationType string   `json:"applicationType"`
	Updated         int64    `json:"updated,omitempty"`
}
