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

// setupActivityTestDB creates a test DB with users and activities tables (PostGIS)
func setupActivityTestDB(t *testing.T) (*postgres.PostgresContainer, *pgxpool.Pool) {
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

	// Users + activities schema (minimal for GetByIDAndUserID test)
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

		CREATE TABLE activities (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name VARCHAR(255),
			sport_type VARCHAR(50) NOT NULL,
			activity_date TIMESTAMP WITH TIME ZONE NOT NULL,
			geometry GEOMETRY(LINESTRING, 4326) NOT NULL,
			distance_meters DECIMAL(10, 2) NOT NULL DEFAULT 0,
			elevation_gain_meters DECIMAL(8, 2) DEFAULT 0,
			elevation_loss_meters DECIMAL(8, 2) DEFAULT 0,
			duration_seconds INTEGER NOT NULL DEFAULT 0,
			avg_heart_rate INTEGER,
			max_heart_rate INTEGER,
			avg_watts INTEGER,
			max_watts INTEGER,
			avg_speed_kmh DECIMAL(5, 2),
			max_speed_kmh DECIMAL(5, 2),
			file_type VARCHAR(10) NOT NULL,
			file_path TEXT,
			processing_status VARCHAR(20) DEFAULT 'pending',
			error_message TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX idx_activities_user_id ON activities(user_id);
		CREATE INDEX idx_activities_geometry ON activities USING GIST(geometry);
	`)
	require.NoError(t, err)

	return pgContainer, pool
}

// TestGetByIDAndUserID_ReturnsNotFoundForOtherUser verifies that requesting an activity
// by ID with a different user_id returns ErrActivityNotFound (authorization: no access to other user's activity).
func TestGetByIDAndUserID_ReturnsNotFoundForOtherUser(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode (requires Docker)")
	}

	pgContainer, pool := setupActivityTestDB(t)
	defer func() {
		pool.Close()
		pgContainer.Terminate(context.Background())
	}()

	userRepo := NewUserRepository(pool)
	activityRepo := NewActivityRepository(pool)

	now := time.Now()
	user1 := &domain.User{
		ID:           uuid.New(),
		Email:        "owner@test.com",
		PasswordHash: "hash",
		Username:     "owner",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	user2 := &domain.User{
		ID:           uuid.New(),
		Email:        "other@test.com",
		PasswordHash: "hash",
		Username:     "other",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	err := userRepo.Create(user1)
	require.NoError(t, err)
	err = userRepo.Create(user2)
	require.NoError(t, err)

	// Activity belongs to user1
	activityID := uuid.New()
	activity := &domain.Activity{
		ID:               activityID,
		UserID:           user1.ID,
		Name:             "User1 Run",
		SportType:        domain.SportTypeRunning,
		ActivityDate:     now,
		Geometry:         []byte{},
		DistanceMeters:   5000,
		DurationSeconds:  1800,
		FileType:         "gpx",
		ProcessingStatus: domain.ProcessingStatusCompleted,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	err = activityRepo.Create(activity)
	require.NoError(t, err)

	// Request activity as user2 (wrong owner) -> must get ErrActivityNotFound
	_, err = activityRepo.GetByIDAndUserID(activityID, user2.ID)
	assert.Error(t, err)
	assert.Equal(t, ErrActivityNotFound, err)

	// Request same activity as user1 (owner) -> must succeed
	found, err := activityRepo.GetByIDAndUserID(activityID, user1.ID)
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, activityID, found.ID)
	assert.Equal(t, user1.ID, found.UserID)
	assert.Equal(t, "User1 Run", found.Name)
}
