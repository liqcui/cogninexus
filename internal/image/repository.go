package image

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Repository handles image management data persistence
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new image repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateRegistry creates a new registry
func (r *Repository) CreateRegistry(ctx context.Context, registry *Registry) error {
	query := `
		INSERT INTO image_registries (
			id, tenant_id, name, type, endpoint, username, password,
			is_default, is_public, description, config, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	registry.ID = uuid.New().String()
	registry.CreatedAt = time.Now()
	registry.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		registry.ID,
		registry.TenantID,
		registry.Name,
		registry.Type,
		registry.Endpoint,
		registry.Username,
		registry.Password,
		registry.IsDefault,
		registry.IsPublic,
		registry.Description,
		registry.Config,
		registry.CreatedAt,
		registry.UpdatedAt,
	)

	return err
}

// GetRegistry retrieves a registry by ID
func (r *Repository) GetRegistry(ctx context.Context, id, tenantID string) (*Registry, error) {
	query := `
		SELECT id, tenant_id, name, type, endpoint, username, password,
		       is_default, is_public, description, config, created_at, updated_at
		FROM image_registries
		WHERE id = $1 AND tenant_id = $2
	`

	registry := &Registry{}
	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&registry.ID,
		&registry.TenantID,
		&registry.Name,
		&registry.Type,
		&registry.Endpoint,
		&registry.Username,
		&registry.Password,
		&registry.IsDefault,
		&registry.IsPublic,
		&registry.Description,
		&registry.Config,
		&registry.CreatedAt,
		&registry.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("registry not found")
		}
		return nil, err
	}

	return registry, nil
}

// ListRegistries lists registries with filters
func (r *Repository) ListRegistries(ctx context.Context, tenantID string, req *ListRegistriesRequest) ([]*Registry, int, error) {
	query := `
		SELECT id, tenant_id, name, type, endpoint, username,
		       is_default, is_public, description, created_at, updated_at
		FROM image_registries
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.Type != "" {
		argCount++
		query += fmt.Sprintf(" AND type = $%d", argCount)
		args = append(args, req.Type)
	}

	if req.IsDefault != nil {
		argCount++
		query += fmt.Sprintf(" AND is_default = $%d", argCount)
		args = append(args, *req.IsDefault)
	}

	if req.IsPublic != nil {
		argCount++
		query += fmt.Sprintf(" AND is_public = $%d", argCount)
		args = append(args, *req.IsPublic)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM image_registries WHERE tenant_id = $1"
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortBy := "created_at"
	if req.SortBy != "" {
		sortBy = req.SortBy
	}
	sortOrder := "DESC"
	if req.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	// Apply pagination
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 50"
	}

	if req.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, req.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	registries := make([]*Registry, 0)
	for rows.Next() {
		registry := &Registry{}
		err := rows.Scan(
			&registry.ID,
			&registry.TenantID,
			&registry.Name,
			&registry.Type,
			&registry.Endpoint,
			&registry.Username,
			&registry.IsDefault,
			&registry.IsPublic,
			&registry.Description,
			&registry.CreatedAt,
			&registry.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		registries = append(registries, registry)
	}

	return registries, total, rows.Err()
}

// UpdateRegistry updates a registry
func (r *Repository) UpdateRegistry(ctx context.Context, id, tenantID string, updates map[string]interface{}) error {
	query := `
		UPDATE image_registries
		SET name = COALESCE($1, name),
		    endpoint = COALESCE($2, endpoint),
		    username = COALESCE($3, username),
		    password = COALESCE($4, password),
		    is_default = COALESCE($5, is_default),
		    is_public = COALESCE($6, is_public),
		    description = COALESCE($7, description),
		    updated_at = $8
		WHERE id = $9 AND tenant_id = $10
	`

	_, err := r.db.ExecContext(ctx, query,
		updates["name"],
		updates["endpoint"],
		updates["username"],
		updates["password"],
		updates["is_default"],
		updates["is_public"],
		updates["description"],
		time.Now(),
		id,
		tenantID,
	)

	return err
}

// DeleteRegistry deletes a registry
func (r *Repository) DeleteRegistry(ctx context.Context, id, tenantID string) error {
	query := "DELETE FROM image_registries WHERE id = $1 AND tenant_id = $2"
	_, err := r.db.ExecContext(ctx, query, id, tenantID)
	return err
}

// CreateImage creates a new image record
func (r *Repository) CreateImage(ctx context.Context, image *Image) error {
	query := `
		INSERT INTO images (
			id, tenant_id, registry_id, name, repository, tag, digest, size,
			architecture, os, author, description, labels, pull_count,
			scan_status, severity, is_public, created_at, updated_at, pushed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
	`

	image.ID = uuid.New().String()
	image.CreatedAt = time.Now()
	image.UpdatedAt = time.Now()
	image.ScanStatus = ScanStatusPending

	_, err := r.db.ExecContext(ctx, query,
		image.ID,
		image.TenantID,
		image.RegistryID,
		image.Name,
		image.Repository,
		image.Tag,
		image.Digest,
		image.Size,
		image.Architecture,
		image.OS,
		image.Author,
		image.Description,
		image.Labels,
		image.PullCount,
		image.ScanStatus,
		image.Severity,
		image.IsPublic,
		image.CreatedAt,
		image.UpdatedAt,
		image.PushedAt,
	)

	return err
}

// GetImage retrieves an image by ID
func (r *Repository) GetImage(ctx context.Context, id, tenantID string) (*Image, error) {
	query := `
		SELECT id, tenant_id, registry_id, name, repository, tag, digest, size,
		       architecture, os, author, description, labels, pull_count,
		       scan_status, severity, is_public, created_at, updated_at, pushed_at
		FROM images
		WHERE id = $1 AND tenant_id = $2
	`

	image := &Image{}
	var pushedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&image.ID,
		&image.TenantID,
		&image.RegistryID,
		&image.Name,
		&image.Repository,
		&image.Tag,
		&image.Digest,
		&image.Size,
		&image.Architecture,
		&image.OS,
		&image.Author,
		&image.Description,
		&image.Labels,
		&image.PullCount,
		&image.ScanStatus,
		&image.Severity,
		&image.IsPublic,
		&image.CreatedAt,
		&image.UpdatedAt,
		&pushedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("image not found")
		}
		return nil, err
	}

	if pushedAt.Valid {
		image.PushedAt = &pushedAt.Time
	}

	return image, nil
}

// ListImages lists images with filters
func (r *Repository) ListImages(ctx context.Context, tenantID string, req *ListImagesRequest) ([]*Image, int, error) {
	query := `
		SELECT id, tenant_id, registry_id, name, repository, tag, size,
		       scan_status, severity, is_public, pull_count, created_at, updated_at
		FROM images
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.RegistryID != "" {
		argCount++
		query += fmt.Sprintf(" AND registry_id = $%d", argCount)
		args = append(args, req.RegistryID)
	}

	if req.Repository != "" {
		argCount++
		query += fmt.Sprintf(" AND repository LIKE $%d", argCount)
		args = append(args, "%"+req.Repository+"%")
	}

	if req.Tag != "" {
		argCount++
		query += fmt.Sprintf(" AND tag = $%d", argCount)
		args = append(args, req.Tag)
	}

	if req.ScanStatus != "" {
		argCount++
		query += fmt.Sprintf(" AND scan_status = $%d", argCount)
		args = append(args, req.ScanStatus)
	}

	if req.Severity != "" {
		argCount++
		query += fmt.Sprintf(" AND severity = $%d", argCount)
		args = append(args, req.Severity)
	}

	if req.IsPublic != nil {
		argCount++
		query += fmt.Sprintf(" AND is_public = $%d", argCount)
		args = append(args, *req.IsPublic)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM images WHERE tenant_id = $1"
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortBy := "created_at"
	if req.SortBy != "" {
		sortBy = req.SortBy
	}
	sortOrder := "DESC"
	if req.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	// Apply pagination
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 50"
	}

	if req.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, req.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	images := make([]*Image, 0)
	for rows.Next() {
		image := &Image{}
		err := rows.Scan(
			&image.ID,
			&image.TenantID,
			&image.RegistryID,
			&image.Name,
			&image.Repository,
			&image.Tag,
			&image.Size,
			&image.ScanStatus,
			&image.Severity,
			&image.IsPublic,
			&image.PullCount,
			&image.CreatedAt,
			&image.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		images = append(images, image)
	}

	return images, total, rows.Err()
}

// UpdateImage updates an image
func (r *Repository) UpdateImage(ctx context.Context, id, tenantID string, updates map[string]interface{}) error {
	query := `
		UPDATE images
		SET scan_status = COALESCE($1, scan_status),
		    severity = COALESCE($2, severity),
		    pull_count = COALESCE($3, pull_count),
		    updated_at = $4
		WHERE id = $5 AND tenant_id = $6
	`

	_, err := r.db.ExecContext(ctx, query,
		updates["scan_status"],
		updates["severity"],
		updates["pull_count"],
		time.Now(),
		id,
		tenantID,
	)

	return err
}

// DeleteImage deletes an image
func (r *Repository) DeleteImage(ctx context.Context, id, tenantID string) error {
	query := "DELETE FROM images WHERE id = $1 AND tenant_id = $2"
	_, err := r.db.ExecContext(ctx, query, id, tenantID)
	return err
}

// CreateTemplate creates a new image template
func (r *Repository) CreateTemplate(ctx context.Context, template *ImageTemplate) error {
	query := `
		INSERT INTO image_templates (
			id, tenant_id, name, category, framework, version, image,
			description, icon, is_official, is_public, gpu_support, config,
			created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`

	template.ID = uuid.New().String()
	template.CreatedAt = time.Now()
	template.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		template.ID,
		template.TenantID,
		template.Name,
		template.Category,
		template.Framework,
		template.Version,
		template.Image,
		template.Description,
		template.Icon,
		template.IsOfficial,
		template.IsPublic,
		template.GPUSupport,
		template.Config,
		template.CreatedBy,
		template.CreatedAt,
		template.UpdatedAt,
	)

	return err
}

// ListTemplates lists image templates with filters
func (r *Repository) ListTemplates(ctx context.Context, tenantID string, req *ListTemplatesRequest) ([]*ImageTemplate, int, error) {
	query := `
		SELECT id, tenant_id, name, category, framework, version, image,
		       description, icon, is_official, is_public, gpu_support, created_at, updated_at
		FROM image_templates
		WHERE (tenant_id = $1 OR is_public = true)
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.Category != "" {
		argCount++
		query += fmt.Sprintf(" AND category = $%d", argCount)
		args = append(args, req.Category)
	}

	if req.Framework != "" {
		argCount++
		query += fmt.Sprintf(" AND framework = $%d", argCount)
		args = append(args, req.Framework)
	}

	if req.IsOfficial != nil {
		argCount++
		query += fmt.Sprintf(" AND is_official = $%d", argCount)
		args = append(args, *req.IsOfficial)
	}

	if req.GPUSupport != nil {
		argCount++
		query += fmt.Sprintf(" AND gpu_support = $%d", argCount)
		args = append(args, *req.GPUSupport)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM image_templates WHERE (tenant_id = $1 OR is_public = true)"
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortBy := "created_at"
	if req.SortBy != "" {
		sortBy = req.SortBy
	}
	sortOrder := "DESC"
	if req.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	// Apply pagination
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 50"
	}

	if req.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, req.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	templates := make([]*ImageTemplate, 0)
	for rows.Next() {
		template := &ImageTemplate{}
		err := rows.Scan(
			&template.ID,
			&template.TenantID,
			&template.Name,
			&template.Category,
			&template.Framework,
			&template.Version,
			&template.Image,
			&template.Description,
			&template.Icon,
			&template.IsOfficial,
			&template.IsPublic,
			&template.GPUSupport,
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		templates = append(templates, template)
	}

	return templates, total, rows.Err()
}

// CreateBuild creates a new image build
func (r *Repository) CreateBuild(ctx context.Context, build *ImageBuild) error {
	query := `
		INSERT INTO image_builds (
			id, tenant_id, user_id, name, registry_id, repository, tag,
			dockerfile, context, build_args, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	build.ID = uuid.New().String()
	build.Status = BuildStatusPending
	build.CreatedAt = time.Now()
	build.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		build.ID,
		build.TenantID,
		build.UserID,
		build.Name,
		build.RegistryID,
		build.Repository,
		build.Tag,
		build.Dockerfile,
		build.Context,
		build.BuildArgs,
		build.Status,
		build.CreatedAt,
		build.UpdatedAt,
	)

	return err
}

// UpdateBuildStatus updates build status
func (r *Repository) UpdateBuildStatus(ctx context.Context, id string, status BuildStatus, imageDigest, errorMsg string) error {
	query := `
		UPDATE image_builds
		SET status = $1,
		    image_digest = $2,
		    error_message = $3,
		    updated_at = $4,
		    completed_at = CASE WHEN $1 IN ('completed', 'failed', 'canceled') THEN $5 ELSE completed_at END
		WHERE id = $6
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query, status, imageDigest, errorMsg, now, now, id)
	return err
}

// GetStatistics retrieves image statistics
func (r *Repository) GetStatistics(ctx context.Context, tenantID string) (*ImageStatistics, error) {
	stats := &ImageStatistics{
		TenantID:     tenantID,
		ByRegistry:   make(map[string]int),
		ByScanStatus: make(map[string]int),
		BySeverity:   make(map[string]int),
	}

	// Total images and size
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(size), 0)
		FROM images
		WHERE tenant_id = $1
	`, tenantID).Scan(&stats.TotalImages, &stats.TotalSize)
	if err != nil {
		return nil, err
	}

	// By registry
	rows, err := r.db.QueryContext(ctx, `
		SELECT registry_id, COUNT(*)
		FROM images
		WHERE tenant_id = $1
		GROUP BY registry_id
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var registryID string
		var count int
		if err := rows.Scan(&registryID, &count); err != nil {
			return nil, err
		}
		stats.ByRegistry[registryID] = count
	}

	// Total builds
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END),
			COALESCE(AVG(duration), 0)
		FROM image_builds
		WHERE tenant_id = $1
	`, tenantID).Scan(&stats.TotalBuilds, &stats.SuccessfulBuilds, &stats.FailedBuilds, &stats.AvgBuildTime)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
