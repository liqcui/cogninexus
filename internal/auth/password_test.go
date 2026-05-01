package auth

import (
	"testing"
)

func TestPasswordManager_HashPassword(t *testing.T) {
	pm := NewPasswordManager(10) // Lower cost for faster tests

	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "valid password",
			password: "SecurePassword123!",
			wantErr:  false,
		},
		{
			name:     "short password",
			password: "short",
			wantErr:  false,
		},
		{
			name:     "long password",
			password: "ThisIsAVeryLongPasswordThatShouldStillWorkFine123456789!@#$%^&*()",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := pm.HashPassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("HashPassword() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && hash == "" {
				t.Error("HashPassword() returned empty hash")
			}
			if !tt.wantErr && hash == tt.password {
				t.Error("HashPassword() returned plaintext password")
			}
		})
	}
}

func TestPasswordManager_VerifyPassword(t *testing.T) {
	pm := NewPasswordManager(10)
	password := "SecurePassword123!"
	hash, err := pm.HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	tests := []struct {
		name     string
		hash     string
		password string
		wantErr  bool
	}{
		{
			name:     "correct password",
			hash:     hash,
			password: password,
			wantErr:  false,
		},
		{
			name:     "incorrect password",
			hash:     hash,
			password: "WrongPassword",
			wantErr:  true,
		},
		{
			name:     "empty password",
			hash:     hash,
			password: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pm.VerifyPassword(tt.hash, tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("VerifyPassword() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPasswordManager_HashAndVerify(t *testing.T) {
	pm := NewPasswordManager(10)

	passwords := []string{
		"password123",
		"MySecureP@ssw0rd!",
		"短密码",
		"emoji🔒password",
	}

	for _, password := range passwords {
		t.Run(password, func(t *testing.T) {
			// Hash the password
			hash, err := pm.HashPassword(password)
			if err != nil {
				t.Fatalf("HashPassword() failed: %v", err)
			}

			// Verify correct password
			if err := pm.VerifyPassword(hash, password); err != nil {
				t.Errorf("VerifyPassword() failed for correct password: %v", err)
			}

			// Verify incorrect password
			if err := pm.VerifyPassword(hash, password+"wrong"); err == nil {
				t.Error("VerifyPassword() should fail for incorrect password")
			}
		})
	}
}

func BenchmarkPasswordManager_HashPassword(b *testing.B) {
	pm := NewPasswordManager(10)
	password := "BenchmarkPassword123!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = pm.HashPassword(password)
	}
}

func BenchmarkPasswordManager_VerifyPassword(b *testing.B) {
	pm := NewPasswordManager(10)
	password := "BenchmarkPassword123!"
	hash, _ := pm.HashPassword(password)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = pm.VerifyPassword(hash, password)
	}
}
