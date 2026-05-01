package image

import (
	"time"
)

// Registry represents a container registry
type Registry struct {
	ID          string       `json:"id"`
	TenantID    string       `json:"tenant_id"`
	Name        string       `json:"name"`
	Type        RegistryType `json:"type"`
	Endpoint    string       `json:"endpoint"`
	Username    string       `json:"username"`
	Password    string       `json:"-"` // Hidden from JSON
	IsDefault   bool         `json:"is_default"`
	IsPublic    bool         `json:"is_public"`
	Description string       `json:"description"`
	Config      string       `json:"config"` // JSON config
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// RegistryType represents the type of registry
type RegistryType string

const (
	RegistryTypeHarbor   RegistryType = "harbor"
	RegistryTypeDockerHub RegistryType = "dockerhub"
	RegistryTypeGCR      RegistryType = "gcr"
	RegistryTypeECR      RegistryType = "ecr"
	RegistryTypeACR      RegistryType = "acr"
	RegistryTypePrivate  RegistryType = "private"
)

// Image represents a container image
type Image struct {
	ID          string      `json:"id"`
	TenantID    string      `json:"tenant_id"`
	RegistryID  string      `json:"registry_id"`
	Name        string      `json:"name"`
	Repository  string      `json:"repository"`
	Tag         string      `json:"tag"`
	Digest      string      `json:"digest"`
	Size        int64       `json:"size"` // bytes
	Architecture string     `json:"architecture"`
	OS          string      `json:"os"`
	Author      string      `json:"author"`
	Description string      `json:"description"`
	Labels      string      `json:"labels"` // JSON labels
	PullCount   int         `json:"pull_count"`
	ScanStatus  ScanStatus  `json:"scan_status"`
	Severity    string      `json:"severity"` // critical, high, medium, low, none
	IsPublic    bool        `json:"is_public"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	PushedAt    *time.Time  `json:"pushed_at,omitempty"`
}

// ScanStatus represents image scan status
type ScanStatus string

const (
	ScanStatusPending   ScanStatus = "pending"
	ScanStatusScanning  ScanStatus = "scanning"
	ScanStatusCompleted ScanStatus = "completed"
	ScanStatusFailed    ScanStatus = "failed"
)

// ImageTemplate represents a pre-configured image template
type ImageTemplate struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"` // ml, dl, jupyter, vscode, custom
	Framework   string    `json:"framework"` // tensorflow, pytorch, jax, etc.
	Version     string    `json:"version"`
	Image       string    `json:"image"` // Full image path
	Description string    `json:"description"`
	Icon        string    `json:"icon"` // URL to icon
	IsOfficial  bool      `json:"is_official"`
	IsPublic    bool      `json:"is_public"`
	GPUSupport  bool      `json:"gpu_support"`
	Config      string    `json:"config"` // JSON config (env vars, volumes, etc.)
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ImageBuild represents an image build job
type ImageBuild struct {
	ID          string      `json:"id"`
	TenantID    string      `json:"tenant_id"`
	UserID      string      `json:"user_id"`
	Name        string      `json:"name"`
	RegistryID  string      `json:"registry_id"`
	Repository  string      `json:"repository"`
	Tag         string      `json:"tag"`
	Dockerfile  string      `json:"dockerfile"` // Dockerfile content
	Context     string      `json:"context"` // Build context (git repo or uploaded files)
	BuildArgs   string      `json:"build_args"` // JSON build arguments
	Status      BuildStatus `json:"status"`
	LogPath     string      `json:"log_path"`
	ErrorMessage string     `json:"error_message,omitempty"`
	StartedAt   *time.Time  `json:"started_at,omitempty"`
	CompletedAt *time.Time  `json:"completed_at,omitempty"`
	Duration    int64       `json:"duration"` // seconds
	ImageID     string      `json:"image_id"`
	ImageDigest string      `json:"image_digest"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// BuildStatus represents build job status
type BuildStatus string

const (
	BuildStatusPending   BuildStatus = "pending"
	BuildStatusBuilding  BuildStatus = "building"
	BuildStatusPushing   BuildStatus = "pushing"
	BuildStatusCompleted BuildStatus = "completed"
	BuildStatusFailed    BuildStatus = "failed"
	BuildStatusCanceled  BuildStatus = "canceled"
)

// ScanResult represents an image vulnerability scan result
type ScanResult struct {
	ID               string    `json:"id"`
	ImageID          string    `json:"image_id"`
	ScannerName      string    `json:"scanner_name"` // trivy, clair, etc.
	ScannerVersion   string    `json:"scanner_version"`
	TotalVulns       int       `json:"total_vulnerabilities"`
	CriticalVulns    int       `json:"critical_vulnerabilities"`
	HighVulns        int       `json:"high_vulnerabilities"`
	MediumVulns      int       `json:"medium_vulnerabilities"`
	LowVulns         int       `json:"low_vulnerabilities"`
	Severity         string    `json:"severity"` // Overall severity
	Vulnerabilities  string    `json:"vulnerabilities"` // JSON array of vulns
	Duration         int64     `json:"duration"` // seconds
	ScannedAt        time.Time `json:"scanned_at"`
}

// Vulnerability represents a single vulnerability
type Vulnerability struct {
	ID          string   `json:"id"` // CVE-ID
	Package     string   `json:"package"`
	Version     string   `json:"version"`
	FixedVersion string  `json:"fixed_version,omitempty"`
	Severity    string   `json:"severity"`
	Description string   `json:"description"`
	Links       []string `json:"links"`
}

// CreateRegistryRequest represents a request to create a registry
type CreateRegistryRequest struct {
	Name        string       `json:"name" binding:"required"`
	Type        RegistryType `json:"type" binding:"required"`
	Endpoint    string       `json:"endpoint" binding:"required"`
	Username    string       `json:"username"`
	Password    string       `json:"password"`
	IsDefault   bool         `json:"is_default"`
	IsPublic    bool         `json:"is_public"`
	Description string       `json:"description"`
	Config      map[string]interface{} `json:"config"`
}

// UpdateRegistryRequest represents a request to update a registry
type UpdateRegistryRequest struct {
	Name        string `json:"name"`
	Endpoint    string `json:"endpoint"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	IsDefault   bool   `json:"is_default"`
	IsPublic    bool   `json:"is_public"`
	Description string `json:"description"`
}

// ListRegistriesRequest represents filters for listing registries
type ListRegistriesRequest struct {
	Type      string `form:"type"`
	IsDefault *bool  `form:"is_default"`
	IsPublic  *bool  `form:"is_public"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// CreateImageRequest represents a request to register an image
type CreateImageRequest struct {
	RegistryID   string `json:"registry_id" binding:"required"`
	Name         string `json:"name" binding:"required"`
	Repository   string `json:"repository" binding:"required"`
	Tag          string `json:"tag" binding:"required"`
	Description  string `json:"description"`
	IsPublic     bool   `json:"is_public"`
}

// ListImagesRequest represents filters for listing images
type ListImagesRequest struct {
	RegistryID   string `form:"registry_id"`
	Repository   string `form:"repository"`
	Tag          string `form:"tag"`
	ScanStatus   string `form:"scan_status"`
	Severity     string `form:"severity"`
	IsPublic     *bool  `form:"is_public"`
	Limit        int    `form:"limit"`
	Offset       int    `form:"offset"`
	SortBy       string `form:"sort_by"`
	SortOrder    string `form:"sort_order"`
}

// CreateTemplateRequest represents a request to create an image template
type CreateTemplateRequest struct {
	Name        string `json:"name" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Framework   string `json:"framework"`
	Version     string `json:"version"`
	Image       string `json:"image" binding:"required"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	IsPublic    bool   `json:"is_public"`
	GPUSupport  bool   `json:"gpu_support"`
	Config      map[string]interface{} `json:"config"`
}

// ListTemplatesRequest represents filters for listing templates
type ListTemplatesRequest struct {
	Category   string `form:"category"`
	Framework  string `form:"framework"`
	IsOfficial *bool  `form:"is_official"`
	IsPublic   *bool  `form:"is_public"`
	GPUSupport *bool  `form:"gpu_support"`
	Limit      int    `form:"limit"`
	Offset     int    `form:"offset"`
	SortBy     string `form:"sort_by"`
	SortOrder  string `form:"sort_order"`
}

// CreateBuildRequest represents a request to build an image
type CreateBuildRequest struct {
	Name       string `json:"name" binding:"required"`
	RegistryID string `json:"registry_id" binding:"required"`
	Repository string `json:"repository" binding:"required"`
	Tag        string `json:"tag" binding:"required"`
	Dockerfile string `json:"dockerfile" binding:"required"`
	Context    string `json:"context"` // Git repo URL or base64 encoded tarball
	BuildArgs  map[string]string `json:"build_args"`
}

// ListBuildsRequest represents filters for listing builds
type ListBuildsRequest struct {
	Status     string    `form:"status"`
	Repository string    `form:"repository"`
	StartDate  time.Time `form:"start_date"`
	EndDate    time.Time `form:"end_date"`
	Limit      int       `form:"limit"`
	Offset     int       `form:"offset"`
	SortBy     string    `form:"sort_by"`
	SortOrder  string    `form:"sort_order"`
}

// ScanImageRequest represents a request to scan an image
type ScanImageRequest struct {
	ImageID string `json:"image_id" binding:"required"`
}

// ImageStatistics represents image statistics
type ImageStatistics struct {
	TenantID         string         `json:"tenant_id"`
	TotalImages      int            `json:"total_images"`
	TotalSize        int64          `json:"total_size"` // bytes
	ByRegistry       map[string]int `json:"by_registry"`
	ByScanStatus     map[string]int `json:"by_scan_status"`
	BySeverity       map[string]int `json:"by_severity"`
	TotalBuilds      int            `json:"total_builds"`
	SuccessfulBuilds int            `json:"successful_builds"`
	FailedBuilds     int            `json:"failed_builds"`
	AvgBuildTime     float64        `json:"avg_build_time"` // seconds
}

// PullImageRequest represents a request to pull an image
type PullImageRequest struct {
	ImageID string `json:"image_id" binding:"required"`
}

// DeleteImageRequest represents a request to delete an image
type DeleteImageRequest struct {
	Force bool `form:"force"` // Force delete even if in use
}
