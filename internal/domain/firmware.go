package domain

// FirmwareVersion represents firmware package information
type FirmwareVersion struct {
	// Version is the firmware version identifier
	Version string `json:"version"`

	// Model is the device model this firmware applies to
	Model string `json:"model"`

	// DownloadURL is the URL to download firmware package
	DownloadURL string `json:"download_url"`

	// Checksum is the firmware package checksum for verification
	Checksum string `json:"checksum"`

	// Size is the firmware package size in bytes
	Size int64 `json:"size"`

	// ReleaseNotes describes changes in this version
	ReleaseNotes string `json:"release_notes,omitempty"`
}
