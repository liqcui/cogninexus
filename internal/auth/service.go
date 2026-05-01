package auth

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles authentication business logic
type Service struct {
	repo            *Repository
	jwtManager      *JWTManager
	passwordManager *PasswordManager
	logger          *zap.Logger
}

// NewService creates a new auth service
func NewService(repo *Repository, jwtManager *JWTManager, passwordManager *PasswordManager) *Service {
	return &Service{
		repo:            repo,
		jwtManager:      jwtManager,
		passwordManager: passwordManager,
		logger:          logger.Get().With(zap.String("component", "auth-service")),
	}
}

// Login authenticates a user and returns tokens
func (s *Service) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Get user by username
	user, err := s.repo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok && appErr.Code == errors.ErrCodeNotFound {
			return nil, errors.New(errors.ErrCodeInvalidCredentials, "invalid username or password")
		}
		return nil, err
	}

	// Check if user is active
	if user.Status != "active" {
		return nil, errors.Forbidden("user account is not active")
	}

	// Verify password
	if err := s.passwordManager.VerifyPassword(user.PasswordHash, req.Password); err != nil {
		s.logger.Warn("Failed password attempt",
			zap.String("username", req.Username),
			zap.String("user_id", user.ID),
		)
		return nil, errors.New(errors.ErrCodeInvalidCredentials, "invalid username or password")
	}

	// Get user roles
	roles, err := s.repo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	// Generate access token
	accessToken, err := s.jwtManager.GenerateToken(user.ID, user.Username, user.TenantID, roles)
	if err != nil {
		s.logger.Error("Failed to generate access token", zap.Error(err))
		return nil, errors.Internal("failed to generate access token", err)
	}

	// Generate refresh token
	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		s.logger.Error("Failed to generate refresh token", zap.Error(err))
		return nil, errors.Internal("failed to generate refresh token", err)
	}

	// Update last login time (async, don't fail if it errors)
	go func() {
		ctx := context.Background()
		if err := s.repo.UpdateLastLogin(ctx, user.ID); err != nil {
			s.logger.Warn("Failed to update last login", zap.Error(err))
		}
	}()

	s.logger.Info("User logged in",
		zap.String("user_id", user.ID),
		zap.String("username", user.Username),
	)

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    15 * 60, // 15 minutes in seconds
		TokenType:    "Bearer",
		User: &UserInfo{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			TenantID:  user.TenantID,
			Roles:     roles,
			Status:    user.Status,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// Register creates a new user account and tenant
func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	// Validate input
	if len(req.Username) < 3 || len(req.Username) > 64 {
		return nil, errors.InvalidRequest("username must be between 3 and 64 characters")
	}
	if len(req.Password) < 8 {
		return nil, errors.InvalidRequest("password must be at least 8 characters")
	}

	// Check if username already exists
	exists, err := s.repo.CheckUsernameExists(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.Conflict("username already exists")
	}

	// Check if email already exists
	exists, err = s.repo.CheckEmailExists(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.Conflict("email already exists")
	}

	// Hash password
	passwordHash, err := s.passwordManager.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("Failed to hash password", zap.Error(err))
		return nil, errors.Internal("failed to hash password", err)
	}

	// Create tenant
	contactEmail := req.ContactEmail
	if contactEmail == "" {
		contactEmail = req.Email
	}

	tenant := &Tenant{
		Name:           req.TenantName,
		ContactEmail:   contactEmail,
		GPUQuota:       0, // Default quota, can be updated by admin
		StorageQuotaGB: 0,
		Status:         "active",
	}

	if err := s.repo.CreateTenant(ctx, tenant); err != nil {
		return nil, err
	}

	// Create user
	user := &User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: passwordHash,
		TenantID:     tenant.ID,
		Status:       "active",
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	// Assign default 'user' role
	if err := s.repo.AssignRoleToUser(ctx, user.ID, "user"); err != nil {
		s.logger.Warn("Failed to assign default role", zap.Error(err))
	}

	s.logger.Info("User registered",
		zap.String("user_id", user.ID),
		zap.String("username", user.Username),
		zap.String("tenant_id", tenant.ID),
	)

	return &RegisterResponse{
		UserID:   user.ID,
		TenantID: tenant.ID,
		Message:  "Registration successful. You can now log in.",
	}, nil
}

// RefreshToken generates a new access token using a refresh token
func (s *Service) RefreshToken(ctx context.Context, req *RefreshRequest) (*RefreshResponse, error) {
	// Validate refresh token
	userID, err := s.jwtManager.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		s.logger.Warn("Invalid refresh token", zap.Error(err))
		return nil, errors.Unauthorized("invalid or expired refresh token")
	}

	// Get user
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Check if user is active
	if user.Status != "active" {
		return nil, errors.Forbidden("user account is not active")
	}

	// Get user roles
	roles, err := s.repo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	// Generate new access token
	accessToken, err := s.jwtManager.GenerateToken(user.ID, user.Username, user.TenantID, roles)
	if err != nil {
		s.logger.Error("Failed to generate access token", zap.Error(err))
		return nil, errors.Internal("failed to generate access token", err)
	}

	s.logger.Info("Token refreshed", zap.String("user_id", user.ID))

	return &RefreshResponse{
		AccessToken: accessToken,
		ExpiresIn:   15 * 60, // 15 minutes in seconds
		TokenType:   "Bearer",
	}, nil
}

// Logout invalidates user tokens (placeholder for token blacklist)
func (s *Service) Logout(ctx context.Context, userID string) error {
	// TODO: Implement token blacklist in Redis
	// For now, just log the logout event
	s.logger.Info("User logged out", zap.String("user_id", userID))
	return nil
}

// ValidateToken validates an access token and returns user info
func (s *Service) ValidateToken(ctx context.Context, token string) (*UserInfo, error) {
	claims, err := s.jwtManager.ValidateToken(token)
	if err != nil {
		return nil, errors.Unauthorized("invalid or expired token")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return nil, errors.Unauthorized("invalid token claims")
	}

	// Get fresh user data
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.Status != "active" {
		return nil, errors.Forbidden("user account is not active")
	}

	roles, _ := claims["roles"].([]string)
	if roles == nil {
		roles, _ = s.repo.GetUserRoles(ctx, user.ID)
	}

	return &UserInfo{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		TenantID:  user.TenantID,
		Roles:     roles,
		Status:    user.Status,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}, nil
}

// GetUserInfo retrieves user information
func (s *Service) GetUserInfo(ctx context.Context, userID string) (*UserInfo, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	roles, err := s.repo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &UserInfo{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		TenantID:  user.TenantID,
		Roles:     roles,
		Status:    user.Status,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}, nil
}
