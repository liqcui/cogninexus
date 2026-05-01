package auth

import (
	"testing"
	"time"
)

func TestJWTManager_GenerateToken(t *testing.T) {
	jwtManager := NewJWTManager("test-secret-key", 15, 7)

	tests := []struct {
		name     string
		userID   string
		username string
		tenantID string
		roles    []string
		wantErr  bool
	}{
		{
			name:     "valid token generation",
			userID:   "user-123",
			username: "testuser",
			tenantID: "tenant-456",
			roles:    []string{"admin", "user"},
			wantErr:  false,
		},
		{
			name:     "minimal token",
			userID:   "user-789",
			username: "minimal",
			tenantID: "tenant-999",
			roles:    []string{"user"},
			wantErr:  false,
		},
		{
			name:     "no roles",
			userID:   "user-000",
			username: "noroles",
			tenantID: "tenant-000",
			roles:    []string{},
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := jwtManager.GenerateToken(tt.userID, tt.username, tt.tenantID, tt.roles)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && token == "" {
				t.Error("GenerateToken() returned empty token")
			}
		})
	}
}

func TestJWTManager_ValidateToken(t *testing.T) {
	jwtManager := NewJWTManager("test-secret-key", 15, 7)

	userID := "user-123"
	username := "testuser"
	tenantID := "tenant-456"
	roles := []string{"admin", "user"}

	token, err := jwtManager.GenerateToken(userID, username, tenantID, roles)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{
			name:    "valid token",
			token:   token,
			wantErr: false,
		},
		{
			name:    "invalid token",
			token:   "invalid.token.here",
			wantErr: true,
		},
		{
			name:    "empty token",
			token:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := jwtManager.ValidateToken(tt.token)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if claims["user_id"] != userID {
					t.Errorf("ValidateToken() user_id = %v, want %v", claims["user_id"], userID)
				}
				if claims["username"] != username {
					t.Errorf("ValidateToken() username = %v, want %v", claims["username"], username)
				}
				if claims["tenant_id"] != tenantID {
					t.Errorf("ValidateToken() tenant_id = %v, want %v", claims["tenant_id"], tenantID)
				}
			}
		})
	}
}

func TestJWTManager_GenerateRefreshToken(t *testing.T) {
	jwtManager := NewJWTManager("test-secret-key", 15, 7)

	tests := []struct {
		name    string
		userID  string
		wantErr bool
	}{
		{
			name:    "valid refresh token",
			userID:  "user-123",
			wantErr: false,
		},
		{
			name:    "empty user ID",
			userID:  "",
			wantErr: false, // Still generates token, but might not be useful
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := jwtManager.GenerateRefreshToken(tt.userID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateRefreshToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && token == "" {
				t.Error("GenerateRefreshToken() returned empty token")
			}
		})
	}
}

func TestJWTManager_ValidateRefreshToken(t *testing.T) {
	jwtManager := NewJWTManager("test-secret-key", 15, 7)

	userID := "user-123"
	refreshToken, err := jwtManager.GenerateRefreshToken(userID)
	if err != nil {
		t.Fatalf("Failed to generate refresh token: %v", err)
	}

	tests := []struct {
		name    string
		token   string
		want    string
		wantErr bool
	}{
		{
			name:    "valid refresh token",
			token:   refreshToken,
			want:    userID,
			wantErr: false,
		},
		{
			name:    "invalid token",
			token:   "invalid.token.here",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := jwtManager.ValidateRefreshToken(tt.token)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRefreshToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ValidateRefreshToken() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestJWTManager_TokenExpiration(t *testing.T) {
	// Create JWT manager with very short expiration for testing
	jwtManager := NewJWTManager("test-secret-key", 0, 0) // 0 minutes = immediate expiration

	token, err := jwtManager.GenerateToken("user-123", "testuser", "tenant-456", []string{"user"})
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Wait a bit to ensure token is expired
	time.Sleep(100 * time.Millisecond)

	// Token should be expired
	_, err = jwtManager.ValidateToken(token)
	if err == nil {
		t.Error("ValidateToken() should fail for expired token")
	}
}

func TestJWTManager_DifferentSecrets(t *testing.T) {
	jwtManager1 := NewJWTManager("secret-1", 15, 7)
	jwtManager2 := NewJWTManager("secret-2", 15, 7)

	token, err := jwtManager1.GenerateToken("user-123", "testuser", "tenant-456", []string{"user"})
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Token signed with secret-1 should not validate with secret-2
	_, err = jwtManager2.ValidateToken(token)
	if err == nil {
		t.Error("ValidateToken() should fail when using different secret")
	}
}

func BenchmarkJWTManager_GenerateToken(b *testing.B) {
	jwtManager := NewJWTManager("test-secret-key", 15, 7)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = jwtManager.GenerateToken("user-123", "testuser", "tenant-456", []string{"admin", "user"})
	}
}

func BenchmarkJWTManager_ValidateToken(b *testing.B) {
	jwtManager := NewJWTManager("test-secret-key", 15, 7)
	token, _ := jwtManager.GenerateToken("user-123", "testuser", "tenant-456", []string{"admin", "user"})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = jwtManager.ValidateToken(token)
	}
}
