package tenant

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Repository handles tenant data persistence
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new tenant repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateTenant creates a new tenant
func (r *Repository) CreateTenant(ctx context.Context, tenant *Tenant) error {
	query := `
		INSERT INTO tenants (
			id, name, display_name, description, contact_email, contact_phone,
			status, gpu_quota, storage_quota_gb, user_limit, settings, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	tenant.ID = uuid.New().String()
	tenant.Status = "active"
	tenant.CreatedAt = time.Now()
	tenant.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		tenant.ID, tenant.Name, tenant.DisplayName, tenant.Description,
		tenant.ContactEmail, tenant.ContactPhone, tenant.Status,
		tenant.GPUQuota, tenant.StorageQuotaGB, tenant.UserLimit,
		tenant.Settings, tenant.CreatedAt, tenant.UpdatedAt,
	)

	return err
}

// GetTenant retrieves a tenant by ID
func (r *Repository) GetTenant(ctx context.Context, id string) (*Tenant, error) {
	query := `
		SELECT id, name, display_name, description, contact_email, contact_phone,
		       status, gpu_quota, storage_quota_gb, user_limit, created_at, updated_at
		FROM tenants
		WHERE id = $1
	`

	tenant := &Tenant{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID, &tenant.Name, &tenant.DisplayName, &tenant.Description,
		&tenant.ContactEmail, &tenant.ContactPhone, &tenant.Status,
		&tenant.GPUQuota, &tenant.StorageQuotaGB, &tenant.UserLimit,
		&tenant.CreatedAt, &tenant.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("tenant not found")
	}

	return tenant, err
}

// UpdateTenant updates a tenant
func (r *Repository) UpdateTenant(ctx context.Context, id string, req *UpdateTenantRequest) error {
	query := `
		UPDATE tenants
		SET display_name = COALESCE(NULLIF($1, ''), display_name),
		    description = COALESCE(NULLIF($2, ''), description),
		    contact_email = COALESCE(NULLIF($3, ''), contact_email),
		    contact_phone = COALESCE(NULLIF($4, ''), contact_phone),
		    gpu_quota = COALESCE($5, gpu_quota),
		    storage_quota_gb = COALESCE($6, storage_quota_gb),
		    user_limit = COALESCE($7, user_limit),
		    status = COALESCE(NULLIF($8, ''), status),
		    updated_at = $9
		WHERE id = $10
	`

	_, err := r.db.ExecContext(ctx, query,
		req.DisplayName, req.Description, req.ContactEmail, req.ContactPhone,
		req.GPUQuota, req.StorageQuotaGB, req.UserLimit, req.Status,
		time.Now(), id,
	)

	return err
}

// ListTenants lists tenants with filters
func (r *Repository) ListTenants(ctx context.Context, req *ListTenantsRequest) ([]*Tenant, int, error) {
	query := `
		SELECT id, name, display_name, description, contact_email, contact_phone,
		       status, gpu_quota, storage_quota_gb, user_limit, created_at, updated_at
		FROM tenants
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if req.Status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, req.Status)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM tenants WHERE 1=1"
	if req.Status != "" {
		countQuery += " AND status = $1"
	}
	var total int
	if req.Status != "" {
		r.db.QueryRowContext(ctx, countQuery, req.Status).Scan(&total)
	} else {
		r.db.QueryRowContext(ctx, countQuery).Scan(&total)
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

	tenants := make([]*Tenant, 0)
	for rows.Next() {
		tenant := &Tenant{}
		err := rows.Scan(
			&tenant.ID, &tenant.Name, &tenant.DisplayName, &tenant.Description,
			&tenant.ContactEmail, &tenant.ContactPhone, &tenant.Status,
			&tenant.GPUQuota, &tenant.StorageQuotaGB, &tenant.UserLimit,
			&tenant.CreatedAt, &tenant.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		tenants = append(tenants, tenant)
	}

	return tenants, total, rows.Err()
}

// CreateUser creates a new user
func (r *Repository) CreateUser(ctx context.Context, user *User, passwordHash string) error {
	query := `
		INSERT INTO users (
			id, tenant_id, username, email, password_hash, full_name, phone_number,
			status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	user.ID = uuid.New().String()
	user.Status = "active"
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.TenantID, user.Username, user.Email, passwordHash,
		user.FullName, user.PhoneNumber, user.Status, user.CreatedAt, user.UpdatedAt,
	)

	return err
}

// GetUser retrieves a user by ID
func (r *Repository) GetUser(ctx context.Context, tenantID, userID string) (*User, error) {
	query := `
		SELECT id, tenant_id, username, email, full_name, phone_number,
		       status, last_login_at, created_at, updated_at
		FROM users
		WHERE id = $1 AND tenant_id = $2
	`

	user := &User{}
	err := r.db.QueryRowContext(ctx, query, userID, tenantID).Scan(
		&user.ID, &user.TenantID, &user.Username, &user.Email,
		&user.FullName, &user.PhoneNumber, &user.Status,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}

	return user, err
}

// UpdateUser updates a user
func (r *Repository) UpdateUser(ctx context.Context, tenantID, userID string, req *UpdateUserRequest) error {
	query := `
		UPDATE users
		SET email = COALESCE(NULLIF($1, ''), email),
		    full_name = COALESCE(NULLIF($2, ''), full_name),
		    phone_number = COALESCE(NULLIF($3, ''), phone_number),
		    status = COALESCE(NULLIF($4, ''), status),
		    updated_at = $5
		WHERE id = $6 AND tenant_id = $7
	`

	_, err := r.db.ExecContext(ctx, query,
		req.Email, req.FullName, req.PhoneNumber, req.Status,
		time.Now(), userID, tenantID,
	)

	return err
}

// DeleteUser deletes a user
func (r *Repository) DeleteUser(ctx context.Context, tenantID, userID string) error {
	query := `DELETE FROM users WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.ExecContext(ctx, query, userID, tenantID)
	return err
}

// ListUsers lists users with filters
func (r *Repository) ListUsers(ctx context.Context, tenantID string, req *ListUsersRequest) ([]*User, int, error) {
	query := `
		SELECT id, tenant_id, username, email, full_name, phone_number,
		       status, last_login_at, created_at, updated_at
		FROM users
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.Status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, req.Status)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM users WHERE tenant_id = $1"
	if req.Status != "" {
		countQuery += " AND status = $2"
	}
	var total int
	if req.Status != "" {
		r.db.QueryRowContext(ctx, countQuery, tenantID, req.Status).Scan(&total)
	} else {
		r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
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

	users := make([]*User, 0)
	for rows.Next() {
		user := &User{}
		err := rows.Scan(
			&user.ID, &user.TenantID, &user.Username, &user.Email,
			&user.FullName, &user.PhoneNumber, &user.Status,
			&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	return users, total, rows.Err()
}

// CreateRole creates a new role
func (r *Repository) CreateRole(ctx context.Context, role *Role) error {
	query := `
		INSERT INTO roles (
			id, tenant_id, name, description, is_system, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	role.ID = uuid.New().String()
	role.IsSystem = false
	role.CreatedAt = time.Now()
	role.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		role.ID, role.TenantID, role.Name, role.Description,
		role.IsSystem, role.CreatedAt, role.UpdatedAt,
	)

	return err
}

// GetRole retrieves a role by ID
func (r *Repository) GetRole(ctx context.Context, tenantID, roleID string) (*Role, error) {
	query := `
		SELECT id, tenant_id, name, description, is_system, created_at, updated_at
		FROM roles
		WHERE id = $1 AND tenant_id = $2
	`

	role := &Role{}
	err := r.db.QueryRowContext(ctx, query, roleID, tenantID).Scan(
		&role.ID, &role.TenantID, &role.Name, &role.Description,
		&role.IsSystem, &role.CreatedAt, &role.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("role not found")
	}

	return role, err
}

// UpdateRole updates a role
func (r *Repository) UpdateRole(ctx context.Context, tenantID, roleID string, req *UpdateRoleRequest) error {
	query := `
		UPDATE roles
		SET name = COALESCE(NULLIF($1, ''), name),
		    description = COALESCE(NULLIF($2, ''), description),
		    updated_at = $3
		WHERE id = $4 AND tenant_id = $5 AND is_system = false
	`

	_, err := r.db.ExecContext(ctx, query,
		req.Name, req.Description, time.Now(), roleID, tenantID,
	)

	return err
}

// DeleteRole deletes a role
func (r *Repository) DeleteRole(ctx context.Context, tenantID, roleID string) error {
	query := `DELETE FROM roles WHERE id = $1 AND tenant_id = $2 AND is_system = false`
	_, err := r.db.ExecContext(ctx, query, roleID, tenantID)
	return err
}

// ListRoles lists roles with filters
func (r *Repository) ListRoles(ctx context.Context, tenantID string, req *ListRolesRequest) ([]*Role, int, error) {
	query := `
		SELECT id, tenant_id, name, description, is_system, created_at, updated_at
		FROM roles
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.IsSystem != nil {
		argCount++
		query += fmt.Sprintf(" AND is_system = $%d", argCount)
		args = append(args, *req.IsSystem)
	}

	// Count total
	var total int
	countQuery := "SELECT COUNT(*) FROM roles WHERE tenant_id = $1"
	r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)

	// Apply sorting
	query += " ORDER BY created_at DESC"

	// Apply pagination
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 50"
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	roles := make([]*Role, 0)
	for rows.Next() {
		role := &Role{}
		err := rows.Scan(
			&role.ID, &role.TenantID, &role.Name, &role.Description,
			&role.IsSystem, &role.CreatedAt, &role.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		roles = append(roles, role)
	}

	return roles, total, rows.Err()
}

// GetTenantStatistics retrieves tenant statistics
func (r *Repository) GetTenantStatistics(ctx context.Context, tenantID string) (*TenantStatistics, error) {
	stats := &TenantStatistics{
		TenantID: tenantID,
	}

	// Get tenant info
	var gpuQuota, storageQuotaGB int
	err := r.db.QueryRowContext(ctx, `
		SELECT gpu_quota, storage_quota_gb FROM tenants WHERE id = $1
	`, tenantID).Scan(&gpuQuota, &storageQuotaGB)
	if err != nil {
		return nil, err
	}
	stats.GPUQuota = gpuQuota
	stats.StorageQuotaGB = storageQuotaGB

	// Get user counts
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END)
		FROM users WHERE tenant_id = $1
	`, tenantID).Scan(&stats.TotalUsers, &stats.ActiveUsers)
	if err != nil {
		return nil, err
	}

	// Get role count
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM roles WHERE tenant_id = $1
	`, tenantID).Scan(&stats.TotalRoles)
	if err != nil {
		return nil, err
	}

	// Calculate utilization
	if stats.GPUQuota > 0 {
		stats.GPUUtilization = float64(stats.GPUUsage) / float64(stats.GPUQuota) * 100
	}
	if stats.StorageQuotaGB > 0 {
		stats.StorageUtilization = float64(stats.StorageUsageGB) / float64(stats.StorageQuotaGB) * 100
	}

	return stats, nil
}

// CreateInvitation creates a tenant invitation
func (r *Repository) CreateInvitation(ctx context.Context, invitation *TenantInvitation) error {
	query := `
		INSERT INTO tenant_invitations (
			id, tenant_id, email, role_id, token, status, invited_by, expires_at, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	invitation.ID = uuid.New().String()
	invitation.Token = uuid.New().String()
	invitation.Status = "pending"
	invitation.ExpiresAt = time.Now().Add(7 * 24 * time.Hour) // 7 days
	invitation.CreatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		invitation.ID, invitation.TenantID, invitation.Email, invitation.RoleID,
		invitation.Token, invitation.Status, invitation.InvitedBy,
		invitation.ExpiresAt, invitation.CreatedAt,
	)

	return err
}

// GetInvitationByToken retrieves an invitation by token
func (r *Repository) GetInvitationByToken(ctx context.Context, token string) (*TenantInvitation, error) {
	query := `
		SELECT id, tenant_id, email, role_id, token, status, invited_by, expires_at, created_at
		FROM tenant_invitations
		WHERE token = $1
	`

	inv := &TenantInvitation{}
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&inv.ID, &inv.TenantID, &inv.Email, &inv.RoleID, &inv.Token,
		&inv.Status, &inv.InvitedBy, &inv.ExpiresAt, &inv.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invitation not found")
	}

	return inv, err
}

// UpdateInvitationStatus updates invitation status
func (r *Repository) UpdateInvitationStatus(ctx context.Context, id, status string) error {
	query := `
		UPDATE tenant_invitations
		SET status = $1, accepted_at = $2
		WHERE id = $3
	`

	var acceptedAt *time.Time
	if status == "accepted" {
		now := time.Now()
		acceptedAt = &now
	}

	_, err := r.db.ExecContext(ctx, query, status, acceptedAt, id)
	return err
}
