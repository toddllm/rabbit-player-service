package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents a player account
type User struct {
	ID           uuid.UUID  `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"` // Never expose password hash
	DisplayName  string     `json:"display_name"`
	CreatedAt    time.Time  `json:"created_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`

	// Profile data
	Level            int    `json:"level"`
	TotalExperience  int64  `json:"total_experience"`
	TotalPlayTime    int64  `json:"total_play_time"` // seconds
	PowerRank        string `json:"power_rank"`
	PvPRank          string `json:"pvp_rank"`

	// Status
	IsActive  bool `json:"is_active"`
	IsBanned  bool `json:"is_banned"`
}

// RegisterRequest represents registration input
type RegisterRequest struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// LoginRequest represents login input
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse represents login output
type LoginResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	User         *User     `json:"user"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// UpdateProfileRequest represents profile update input
type UpdateProfileRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	// Add more updateable fields as needed
}

// Validate validates registration input
func (r *RegisterRequest) Validate() error {
	if len(r.Username) < 3 || len(r.Username) > 20 {
		return ErrInvalidUsername
	}
	if len(r.Password) < 8 {
		return ErrPasswordTooShort
	}
	if len(r.Email) < 3 || !isValidEmail(r.Email) {
		return ErrInvalidEmail
	}
	if len(r.DisplayName) < 1 || len(r.DisplayName) > 50 {
		return ErrInvalidDisplayName
	}
	return nil
}

// Validate validates login input
func (r *LoginRequest) Validate() error {
	if len(r.Username) == 0 {
		return ErrInvalidUsername
	}
	if len(r.Password) == 0 {
		return ErrPasswordRequired
	}
	return nil
}

// Simple email validation
func isValidEmail(email string) bool {
	// Basic check - in production use a proper regex or library
	return len(email) > 3 &&
	       contains(email, "@") &&
	       contains(email, ".")
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
