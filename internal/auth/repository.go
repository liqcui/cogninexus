package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Repository handles database operations for authentication
type Repository struct {
	db     *database.PostgresClient
	logger *zap.Logger
}

// NewRepository creates a new auth repository
func NewRepository(db *database.PostgresClient) *Repository {
	return &Repository{
		db:     db,
		logger: logger.Get().With(zap.String("component", "auth-repository")),
	}
}

// CreateTenant creates a new tenant
func (r *Repository) CreateTenant(ctx context.Context, tenant *Tenant) error {
	query := `
		INSERT INTO tenants (name, contact_email, gpu_quota, storage_quota_gb, status, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`

	var metadataJSON []byte
	var err error
	if tenant.Metadata != nil {
		metadataJSON, err = json.Marshal(tenant.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	} else {
		// Use empty JSON object for nil metadata
		metadataJSON = []byte("{}")
	}

	err = r.db.DB.QueryRowContext(
		ctx,
		query,
		tenant.Name,
		tenant.ContactEmail,
		tenant.GPUQuota,
		tenant.StorageQuotaGB,
		tenant.Status,
		metadataJSON,
	).Scan(&tenant.ID, &tenant.CreatedAt, &tenant.UpdatedAt)

	if err != nil {
		r.logger.Error("Failed to create tenant", zap.Error(err), zap.String("name", tenant.Name))
		return errors.Wrap(errors.ErrCodeInternal, "failed to create tenant", err)
	}

	r.logger.Info("Tenant created", zap.String("tenant_id", tenant.ID), zap.String("name", tenant.Name))
	return nil
}

// CreateUser creates a new user
func (r *Repository) CreateUser(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (username, email, password_hash, tenant_id, status, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`

	var metadataJSON []byte
	var err error
	if user.Metadata != nil {
		metadataJSON, err = json.Marshal(user.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	} else {
		// Use empty JSON object for nil metadata
		metadataJSON = []byte("{}")
	}

	err = r.db.DB.QueryRowContext(
		ctx,
		query,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.TenantID,
		user.Status,
		metadataJSON,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		r.logger.Error("Failed to create user", zap.Error(err), zap.String("username", user.Username))
		return errors.Wrap(errors.ErrCodeInternal, "failed to create user", err)
	}

	r.logger.Info("User created", zap.String("user_id", user.ID), zap.String("username", user.Username))
	return nil
}

// GetUserByUsername retrieves a user by username
func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	query := `
		SELECT id, username, email, password_hash, tenant_id, status, metadata,
		       created_at, updated_at, last_login_at
		FROM users
		WHERE username = $1
	`

	user := &User{}
	var metadataJSON []byte
	var lastLoginAt sql.NullTime

	err := r.db.DB.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.TenantID,
		&user.Status,
		&metadataJSON,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLoginAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.NotFound("user")
	}
	if err != nil {
		r.logger.Error("Failed to get user", zap.Error(err), zap.String("username", username))
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to get user", err)
	}

	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &user.Metadata); err != nil {
			r.logger.Warn("Failed to unmarshal user metadata", zap.Error(err))
		}
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// GetUserByEmail retrieves a user by email
func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT id, username, email, password_hash, tenant_id, status, metadata,
		       created_at, updated_at, last_login_at
		FROM users
		WHERE email = $1
	`

	user := &User{}
	var metadataJSON []byte
	var lastLoginAt sql.NullTime

	err := r.db.DB.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.TenantID,
		&user.Status,
		&metadataJSON,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLoginAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.NotFound("user")
	}
	if err != nil {
		r.logger.Error("Failed to get user by email", zap.Error(err), zap.String("email", email))
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to get user", err)
	}

	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &user.Metadata); err != nil {
			r.logger.Warn("Failed to unmarshal user metadata", zap.Error(err))
		}
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func (r *Repository) GetUserByID(ctx context.Context, userID string) (*User, error) {
	query := `
		SELECT id, username, email, password_hash, tenant_id, status, metadata,
		       created_at, updated_at, last_login_at
		FROM users
		WHERE id = $1
	`

	user := &User{}
	var metadataJSON []byte
	var lastLoginAt sql.NullTime

	err := r.db.DB.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.TenantID,
		&user.Status,
		&metadataJSON,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLoginAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.NotFound("user")
	}
	if err != nil {
		r.logger.Error("Failed to get user by ID", zap.Error(err), zap.String("user_id", userID))
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to get user", err)
	}

	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &user.Metadata); err != nil {
			r.logger.Warn("Failed to unmarshal user metadata", zap.Error(err))
		}
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// UpdateLastLogin updates the user's last login time
func (r *Repository) UpdateLastLogin(ctx context.Context, userID string) error {
	query := `
		UPDATE users
		SET last_login_at = $1
		WHERE id = $2
	`

	_, err := r.db.DB.ExecContext(ctx, query, time.Now(), userID)
	if err != nil {
		r.logger.Error("Failed to update last login", zap.Error(err), zap.String("user_id", userID))
		return errors.Wrap(errors.ErrCodeInternal, "failed to update last login", err)
	}

	return nil
}

// GetUserRoles retrieves roles for a user
func (r *Repository) GetUserRoles(ctx context.Context, userID string) ([]string, error) {
	query := `
		SELECT r.name
		FROM roles r
		INNER JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`

	rows, err := r.db.DB.QueryContext(ctx, query, userID)
	if err != nil {
		r.logger.Error("Failed to get user roles", zap.Error(err), zap.String("user_id", userID))
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to get user roles", err)
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			r.logger.Error("Failed to scan role", zap.Error(err))
			continue
		}
		roles = append(roles, role)
	}

	if len(roles) == 0 {
		// Assign default 'user' role if no roles found
		roles = []string{"user"}
	}

	return roles, nil
}

// AssignRoleToUser assigns a role to a user
func (r *Repository) AssignRoleToUser(ctx context.Context, userID, roleName string) error {
	query := `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = $2
		ON CONFLICT DO NOTHING
	`

	_, err := r.db.DB.ExecContext(ctx, query, userID, roleName)
	if err != nil {
		r.logger.Error("Failed to assign role to user",
			zap.Error(err),
			zap.String("user_id", userID),
			zap.String("role", roleName),
		)
		return errors.Wrap(errors.ErrCodeInternal, "failed to assign role", err)
	}

	r.logger.Info("Role assigned to user",
		zap.String("user_id", userID),
		zap.String("role", roleName),
	)
	return nil
}

// CheckUsernameExists checks if a username already exists
func (r *Repository) CheckUsernameExists(ctx context.Context, username string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`

	var exists bool
	err := r.db.DB.QueryRowContext(ctx, query, username).Scan(&exists)
	if err != nil {
		r.logger.Error("Failed to check username", zap.Error(err), zap.String("username", username))
		return false, errors.Wrap(errors.ErrCodeInternal, "failed to check username", err)
	}

	return exists, nil
}

// CheckEmailExists checks if an email already exists
func (r *Repository) CheckEmailExists(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := r.db.DB.QueryRowContext(ctx, query, email).Scan(&exists)
	if err != nil {
		r.logger.Error("Failed to check email", zap.Error(err), zap.String("email", email))
		return false, errors.Wrap(errors.ErrCodeInternal, "failed to check email", err)
	}

	return exists, nil
}
