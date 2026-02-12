package repository

import (
	"context"
	"testing"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupUserTestDB(t *testing.T) (*postgres.PostgresContainer, *pgxpool.Pool) {
	ctx := context.Background()

	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgis/postgis:16-3.4"),
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	// Run migrations
	_, err = pool.Exec(ctx, `
		CREATE EXTENSION IF NOT EXISTS postgis;
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
		
		CREATE TABLE users (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			username VARCHAR(100) UNIQUE NOT NULL,
			first_name VARCHAR(100),
			last_name VARCHAR(100),
			avatar_url TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);
	`)
	require.NoError(t, err)

	return pgContainer, pool
}

func TestUserRepository_Create(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode (requires Docker)")
	}
	pgContainer, pool := setupUserTestDB(t)
	defer func() {
		pool.Close()
		pgContainer.Terminate(context.Background())
	}()

	repo := NewUserRepository(pool)

	tests := []struct {
		name          string
		user          *domain.User
		expectedError error
	}{
		{
			name: "successful creation",
			user: &domain.User{
				ID:           uuid.New(),
				Email:        "test@example.com",
				PasswordHash: "hashed_password",
				Username:     "testuser",
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			},
			expectedError: nil,
		},
		{
			name: "duplicate email",
			user: &domain.User{
				ID:           uuid.New(),
				Email:        "test@example.com", // Same email
				PasswordHash: "hashed_password",
				Username:     "anotheruser",
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			},
			expectedError: ErrUserExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Create(tt.user)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
			} else {
				assert.NoError(t, err)

				// Verify user was created
				created, err := repo.GetByID(tt.user.ID)
				assert.NoError(t, err)
				assert.Equal(t, tt.user.Email, created.Email)
				assert.Equal(t, tt.user.Username, created.Username)
			}
		})
	}
}

func TestUserRepository_GetByEmail(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode (requires Docker)")
	}
	pgContainer, pool := setupUserTestDB(t)
	defer func() {
		pool.Close()
		pgContainer.Terminate(context.Background())
	}()

	repo := NewUserRepository(pool)

	// Create a test user
	user := &domain.User{
		ID:           uuid.New(),
		Email:        "getbyemail@example.com",
		PasswordHash: "hashed_password",
		Username:     "getbyemail",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.Create(user)
	require.NoError(t, err)

	tests := []struct {
		name          string
		email         string
		expectedError error
	}{
		{
			name:          "user found",
			email:         "getbyemail@example.com",
			expectedError: nil,
		},
		{
			name:          "user not found",
			email:         "notfound@example.com",
			expectedError: ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := repo.GetByEmail(tt.email)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
				assert.Nil(t, found)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, found)
				assert.Equal(t, tt.email, found.Email)
			}
		})
	}
}
