package tenant

import (
	"context"
	"database/sql"
	"fmt"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles tenant business logic
type Service struct {
	repo   *Repository
	logger *zap.Logger
}

// NewService creates a new tenant service
func NewService(db *sql.DB) *Service {
	return &Service{
		repo:   NewRepository(db),
		logger: logger.Get().With(zap.String("component", "tenant-service")),
	}
}

// CreateTenant creates a new tenant
func (s *Service) CreateTenant(ctx context.Context, req *CreateTenantRequest) (*Tenant, error) {
	s.logger.Info("Creating tenant",
		zap.String("name", req.Name),
	)

	tenant := &Tenant{
		Name:           req.Name,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		ContactEmail:   req.ContactEmail,
		ContactPhone:   req.ContactPhone,
		GPUQuota:       req.GPUQuota,
		StorageQuotaGB: req.StorageQuotaGB,
		UserLimit:      req.UserLimit,
	}

	if err := s.repo.CreateTenant(ctx, tenant); err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	return tenant, nil
}

// GetTenant retrieves a tenant by ID
func (s *Service) GetTenant(ctx context.Context, id string) (*Tenant, error) {
	return s.repo.GetTenant(ctx, id)
}

// UpdateTenant updates a tenant
func (s *Service) UpdateTenant(ctx context.Context, id string, req *UpdateTenantRequest) (*Tenant, error) {
	s.logger.Info("Updating tenant",
		zap.String("tenant_id", id),
	)

	if err := s.repo.UpdateTenant(ctx, id, req); err != nil {
		return nil, fmt.Errorf("failed to update tenant: %w", err)
	}

	return s.repo.GetTenant(ctx, id)
}

// ListTenants lists tenants
func (s *Service) ListTenants(ctx context.Context, req *ListTenantsRequest) ([]*Tenant, int, error) {
	return s.repo.ListTenants(ctx, req)
}

// CreateUser creates a new user
func (s *Service) CreateUser(ctx context.Context, tenantID string, req *CreateUserRequest) (*User, error) {
	s.logger.Info("Creating user",
		zap.String("tenant_id", tenantID),
		zap.String("username", req.Username),
	)

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &User{
		TenantID:    tenantID,
		Username:    req.Username,
		Email:       req.Email,
		FullName:    req.FullName,
		PhoneNumber: req.PhoneNumber,
	}

	if err := s.repo.CreateUser(ctx, user, string(passwordHash)); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUser retrieves a user by ID
func (s *Service) GetUser(ctx context.Context, tenantID, userID string) (*User, error) {
	return s.repo.GetUser(ctx, tenantID, userID)
}

// UpdateUser updates a user
func (s *Service) UpdateUser(ctx context.Context, tenantID, userID string, req *UpdateUserRequest) (*User, error) {
	s.logger.Info("Updating user",
		zap.String("tenant_id", tenantID),
		zap.String("user_id", userID),
	)

	if err := s.repo.UpdateUser(ctx, tenantID, userID, req); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return s.repo.GetUser(ctx, tenantID, userID)
}

// DeleteUser deletes a user
func (s *Service) DeleteUser(ctx context.Context, tenantID, userID string) error {
	s.logger.Info("Deleting user",
		zap.String("tenant_id", tenantID),
		zap.String("user_id", userID),
	)

	return s.repo.DeleteUser(ctx, tenantID, userID)
}

// ListUsers lists users
func (s *Service) ListUsers(ctx context.Context, tenantID string, req *ListUsersRequest) ([]*User, int, error) {
	return s.repo.ListUsers(ctx, tenantID, req)
}

// CreateRole creates a new role
func (s *Service) CreateRole(ctx context.Context, tenantID string, req *CreateRoleRequest) (*Role, error) {
	s.logger.Info("Creating role",
		zap.String("tenant_id", tenantID),
		zap.String("name", req.Name),
	)

	role := &Role{
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.repo.CreateRole(ctx, role); err != nil {
		return nil, fmt.Errorf("failed to create role: %w", err)
	}

	return role, nil
}

// GetRole retrieves a role by ID
func (s *Service) GetRole(ctx context.Context, tenantID, roleID string) (*Role, error) {
	return s.repo.GetRole(ctx, tenantID, roleID)
}

// UpdateRole updates a role
func (s *Service) UpdateRole(ctx context.Context, tenantID, roleID string, req *UpdateRoleRequest) (*Role, error) {
	s.logger.Info("Updating role",
		zap.String("tenant_id", tenantID),
		zap.String("role_id", roleID),
	)

	if err := s.repo.UpdateRole(ctx, tenantID, roleID, req); err != nil {
		return nil, fmt.Errorf("failed to update role: %w", err)
	}

	return s.repo.GetRole(ctx, tenantID, roleID)
}

// DeleteRole deletes a role
func (s *Service) DeleteRole(ctx context.Context, tenantID, roleID string) error {
	s.logger.Info("Deleting role",
		zap.String("tenant_id", tenantID),
		zap.String("role_id", roleID),
	)

	return s.repo.DeleteRole(ctx, tenantID, roleID)
}

// ListRoles lists roles
func (s *Service) ListRoles(ctx context.Context, tenantID string, req *ListRolesRequest) ([]*Role, int, error) {
	return s.repo.ListRoles(ctx, tenantID, req)
}

// GetTenantStatistics retrieves tenant statistics
func (s *Service) GetTenantStatistics(ctx context.Context, tenantID string) (*TenantStatistics, error) {
	return s.repo.GetTenantStatistics(ctx, tenantID)
}

// InviteUser creates a tenant invitation
func (s *Service) InviteUser(ctx context.Context, tenantID, invitedBy string, req *InviteUserRequest) (*TenantInvitation, error) {
	s.logger.Info("Inviting user",
		zap.String("tenant_id", tenantID),
		zap.String("email", req.Email),
	)

	invitation := &TenantInvitation{
		TenantID:  tenantID,
		Email:     req.Email,
		RoleID:    req.RoleID,
		InvitedBy: invitedBy,
	}

	if err := s.repo.CreateInvitation(ctx, invitation); err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}

	// TODO: Send invitation email

	return invitation, nil
}

// AcceptInvitation accepts a tenant invitation
func (s *Service) AcceptInvitation(ctx context.Context, req *AcceptInvitationRequest) (*User, error) {
	s.logger.Info("Accepting invitation",
		zap.String("token", req.Token),
	)

	// Get invitation
	invitation, err := s.repo.GetInvitationByToken(ctx, req.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to get invitation: %w", err)
	}

	// Validate invitation
	if invitation.Status != "pending" {
		return nil, fmt.Errorf("invitation is not pending")
	}

	// Create user
	createUserReq := &CreateUserRequest{
		Username: req.Username,
		Email:    invitation.Email,
		Password: req.Password,
		FullName: req.FullName,
		RoleIDs:  []string{invitation.RoleID},
	}

	user, err := s.CreateUser(ctx, invitation.TenantID, createUserReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Update invitation status
	if err := s.repo.UpdateInvitationStatus(ctx, invitation.ID, "accepted"); err != nil {
		s.logger.Error("Failed to update invitation status", zap.Error(err))
	}

	return user, nil
}
