package repositories

import (
	"database/sql"
	"errors"
	"time"

	"incident-dashboard/internal/models"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// UserRepository handles database operations for users
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// InitSchema creates the users table if it doesn't exist
func (r *UserRepository) InitSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		email VARCHAR(255) NOT NULL UNIQUE,
		name VARCHAR(255) NOT NULL,
		password_hash VARCHAR(255),
		google_id VARCHAR(255) UNIQUE,
		avatar_url TEXT,
		role VARCHAR(50) NOT NULL DEFAULT 'user',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		CONSTRAINT email_unique UNIQUE (email)
	);

	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_google_id ON users(google_id);
	`
	_, err := r.db.Exec(query)
	return err
}

// FindByID retrieves a user by their ID
func (r *UserRepository) FindByID(id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, email, name, password_hash, google_id, avatar_url, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user models.User
	var passwordHash, googleID, avatarURL sql.NullString

	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&passwordHash,
		&googleID,
		&avatarURL,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	user.PasswordHash = passwordHash.String
	user.GoogleID = googleID.String
	user.AvatarURL = avatarURL.String

	return &user, nil
}

// FindByEmail retrieves a user by their email
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, email, name, password_hash, google_id, avatar_url, role, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var user models.User
	var passwordHash, googleID, avatarURL sql.NullString

	err := r.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&passwordHash,
		&googleID,
		&avatarURL,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	user.PasswordHash = passwordHash.String
	user.GoogleID = googleID.String
	user.AvatarURL = avatarURL.String

	return &user, nil
}

// FindByGoogleID retrieves a user by their Google ID
func (r *UserRepository) FindByGoogleID(googleID string) (*models.User, error) {
	query := `
		SELECT id, email, name, password_hash, google_id, avatar_url, role, created_at, updated_at
		FROM users
		WHERE google_id = $1
	`

	var user models.User
	var passwordHash, googleIDVal, avatarURL sql.NullString

	err := r.db.QueryRow(query, googleID).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&passwordHash,
		&googleIDVal,
		&avatarURL,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	user.PasswordHash = passwordHash.String
	user.GoogleID = googleIDVal.String
	user.AvatarURL = avatarURL.String

	return &user, nil
}

// Create creates a new user
func (r *UserRepository) Create(req *models.UserCreateRequest) (*models.User, error) {
	// Check if this is the first user (becomes admin)
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return nil, err
	}

	role := "user"
	if count == 0 {
		role = "admin"
	}

	query := `
		INSERT INTO users (email, name, password_hash, google_id, avatar_url, role)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), $6)
		RETURNING id, email, name, password_hash, google_id, avatar_url, role, created_at, updated_at
	`

	var user models.User
	var passwordHash, googleID, avatarURL sql.NullString

	err = r.db.QueryRow(query, req.Email, req.Name, req.Password, req.GoogleID, req.AvatarURL, role).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&passwordHash,
		&googleID,
		&avatarURL,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		// Check for duplicate email error
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return nil, models.ErrConflict
			}
		}
		return nil, err
	}

	user.PasswordHash = passwordHash.String
	user.GoogleID = googleID.String
	user.AvatarURL = avatarURL.String

	return &user, nil
}

// CreateWithGoogle creates or retrieves a user via Google OAuth
func (r *UserRepository) CreateWithGoogle(googleID, email, name, avatarURL string) (*models.User, error) {
	// First try to find existing user
	user, err := r.FindByGoogleID(googleID)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	// Check if this is the first user (becomes admin)
	var count int
	err = r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return nil, err
	}

	role := "user"
	if count == 0 {
		role = "admin"
	}

	query := `
		INSERT INTO users (email, name, google_id, avatar_url, role)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (google_id) DO UPDATE
		SET name = EXCLUDED.name, avatar_url = EXCLUDED.avatar_url, updated_at = NOW()
		RETURNING id, email, name, password_hash, google_id, avatar_url, role, created_at, updated_at
	`

	var newUser models.User
	var passwordHash, googleIDVal, avatarURLVal sql.NullString

	err = r.db.QueryRow(query, email, name, googleID, avatarURL, role).Scan(
		&newUser.ID,
		&newUser.Email,
		&newUser.Name,
		&passwordHash,
		&googleIDVal,
		&avatarURLVal,
		&newUser.Role,
		&newUser.CreatedAt,
		&newUser.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	newUser.PasswordHash = passwordHash.String
	newUser.GoogleID = googleIDVal.String
	newUser.AvatarURL = avatarURLVal.String

	return &newUser, nil
}

// Update updates user information
func (r *UserRepository) Update(id uuid.UUID, name, avatarURL string) (*models.User, error) {
	query := `
		UPDATE users
		SET name = $2, avatar_url = NULLIF($3, ''), updated_at = NOW()
		WHERE id = $1
		RETURNING id, email, name, password_hash, google_id, avatar_url, role, created_at, updated_at
	`

	var user models.User
	var passwordHash, googleID, avatarURLVal sql.NullString

	err := r.db.QueryRow(query, id, name, avatarURL).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&passwordHash,
		&googleID,
		&avatarURLVal,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	user.PasswordHash = passwordHash.String
	user.GoogleID = googleID.String
	user.AvatarURL = avatarURLVal.String

	return &user, nil
}

// UpdateLastLogin updates the user's last login timestamp
func (r *UserRepository) UpdateLastLogin(id uuid.UUID) error {
	query := `UPDATE users SET updated_at = $2 WHERE id = $1`
	_, err := r.db.Exec(query, id, time.Now())
	return err
}