package database

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/toddllm/rabbit-player-service/internal/models"
)

// UserRepository handles user database operations
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository creates a new user repository
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// CreateUser creates a new user
func (r *UserRepository) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (
			id, username, email, password_hash, display_name,
			created_at, level, total_experience, total_play_time,
			power_rank, pvp_rank, is_active, is_banned
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	_, err := r.pool.Exec(ctx, query,
		user.ID,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.DisplayName,
		user.CreatedAt,
		user.Level,
		user.TotalExperience,
		user.TotalPlayTime,
		user.PowerRank,
		user.PvPRank,
		user.IsActive,
		user.IsBanned,
	)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// GetUserByID retrieves a user by ID
func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, display_name,
		       created_at, last_login_at, level, total_experience, total_play_time,
		       power_rank, pvp_rank, is_active, is_banned
		FROM users
		WHERE id = $1
	`

	user := &models.User{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.DisplayName,
		&user.CreatedAt,
		&user.LastLoginAt,
		&user.Level,
		&user.TotalExperience,
		&user.TotalPlayTime,
		&user.PowerRank,
		&user.PvPRank,
		&user.IsActive,
		&user.IsBanned,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByUsername retrieves a user by username
func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, display_name,
		       created_at, last_login_at, level, total_experience, total_play_time,
		       power_rank, pvp_rank, is_active, is_banned
		FROM users
		WHERE username = $1
	`

	user := &models.User{}
	err := r.pool.QueryRow(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.DisplayName,
		&user.CreatedAt,
		&user.LastLoginAt,
		&user.Level,
		&user.TotalExperience,
		&user.TotalPlayTime,
		&user.PowerRank,
		&user.PvPRank,
		&user.IsActive,
		&user.IsBanned,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// UpdateLastLogin updates user's last login timestamp
func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE users SET last_login_at = $1 WHERE id = $2`
	now := time.Now()
	_, err := r.pool.Exec(ctx, query, now, userID)
	return err
}

// UpdateProfile updates user profile information
func (r *UserRepository) UpdateProfile(ctx context.Context, userID uuid.UUID, req *models.UpdateProfileRequest) error {
	// Build dynamic update query based on non-nil fields
	query := `UPDATE users SET `
	args := []interface{}{}
	argIndex := 1

	if req.DisplayName != nil {
		query += fmt.Sprintf("display_name = $%d, ", argIndex)
		args = append(args, *req.DisplayName)
		argIndex++
	}

	// Remove trailing comma and add WHERE clause
	if len(args) == 0 {
		return nil // Nothing to update
	}

	query = query[:len(query)-2] // Remove trailing ", "
	query += fmt.Sprintf(" WHERE id = $%d", argIndex)
	args = append(args, userID)

	_, err := r.pool.Exec(ctx, query, args...)
	return err
}

// UsernameExists checks if a username already exists
func (r *UserRepository) UsernameExists(ctx context.Context, username string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, username).Scan(&exists)
	return exists, err
}

// EmailExists checks if an email already exists
func (r *UserRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, email).Scan(&exists)
	return exists, err
}

// InitSchema creates the users table if it doesn't exist
func InitSchema(ctx context.Context, pool *pgxpool.Pool) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY,
		username VARCHAR(20) UNIQUE NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		display_name VARCHAR(50) NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		last_login_at TIMESTAMP,
		level INTEGER NOT NULL DEFAULT 1,
		total_experience BIGINT NOT NULL DEFAULT 0,
		total_play_time BIGINT NOT NULL DEFAULT 0,
		power_rank VARCHAR(50) NOT NULL DEFAULT 'warren-rookie',
		pvp_rank VARCHAR(50) NOT NULL DEFAULT 'burrow-bronze',
		is_active BOOLEAN NOT NULL DEFAULT TRUE,
		is_banned BOOLEAN NOT NULL DEFAULT FALSE,
		created_index_at TIMESTAMP NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);
	`

	_, err := pool.Exec(ctx, schema)
	return err
}
