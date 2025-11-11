package models

import "errors"

// Domain errors
var (
	// Validation errors
	ErrInvalidUsername     = errors.New("username must be 3-20 characters")
	ErrInvalidEmail        = errors.New("invalid email address")
	ErrInvalidDisplayName  = errors.New("display name must be 1-50 characters")
	ErrPasswordTooShort    = errors.New("password must be at least 8 characters")
	ErrPasswordRequired    = errors.New("password is required")

	// Auth errors
	ErrInvalidCredentials  = errors.New("invalid username or password")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrInvalidToken        = errors.New("invalid or expired token")
	ErrTokenExpired        = errors.New("token has expired")

	// User errors
	ErrUserNotFound        = errors.New("user not found")
	ErrUserAlreadyExists   = errors.New("username or email already exists")
	ErrUserBanned          = errors.New("user account is banned")
	ErrUserInactive        = errors.New("user account is inactive")

	// Database errors
	ErrDatabaseConnection  = errors.New("database connection failed")
	ErrDatabaseQuery       = errors.New("database query failed")
)
