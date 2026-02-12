package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/internal/middleware"
	"github.com/fittrack/api/internal/repository"
	"github.com/fittrack/api/internal/service"
	"github.com/fittrack/api/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// setupHandlerTestDB creates Postgres with users + activities for handler integration tests
func setupHandlerTestDB(t *testing.T) (*postgres.PostgresContainer, *pgxpool.Pool) {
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
			avg_heart_rate INTEGER, max_heart_rate INTEGER,
			avg_watts INTEGER, max_watts INTEGER,
			avg_speed_kmh DECIMAL(5, 2), max_speed_kmh DECIMAL(5, 2),
			file_type VARCHAR(10) NOT NULL, file_path TEXT,
			processing_status VARCHAR(20) DEFAULT 'pending', error_message TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX idx_activities_user_id ON activities(user_id);
		CREATE INDEX idx_activities_geometry ON activities USING GIST(geometry);
	`)
	require.NoError(t, err)

	return pgContainer, pool
}

// TestGetActivity_Returns404WhenActivityBelongsToOtherUser is an integration test:
// GET /api/v1/activities/:id with token of user B must return 404 when the activity belongs to user A.
func TestGetActivity_Returns404WhenActivityBelongsToOtherUser(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode (requires Docker)")
	}

	pgContainer, pool := setupHandlerTestDB(t)
	defer func() {
		pool.Close()
		pgContainer.Terminate(context.Background())
	}()

	userRepo := repository.NewUserRepository(pool)
	activityRepo := repository.NewActivityRepository(pool)
	activityService := service.NewActivityService(activityRepo, "")
	jwtMgr := jwt.NewManager("test-access-secret", "test-refresh-secret", 15*time.Minute, 24*time.Hour)
	activityHandler := NewActivityHandler(activityService)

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
	require.NoError(t, userRepo.Create(user1))
	require.NoError(t, userRepo.Create(user2))

	activityID := uuid.New()
	activity := &domain.Activity{
		ID:               activityID,
		UserID:           user1.ID,
		Name:             "Owner Run",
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
	require.NoError(t, activityRepo.Create(activity))

	// JWT for user2 (not the owner)
	token, err := jwtMgr.GenerateAccessToken(user2.ID.String(), user2.Username)
	require.NoError(t, err)

	// Router: GET /api/v1/activities/:id with real Auth middleware (JWT validation)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	api := router.Group("/api/v1")
	api.Use(middleware.Auth(jwtMgr))
	api.GET("/activities/:id", activityHandler.Get)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/activities/"+activityID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Contains(t, rec.Body.String(), "activity not found")
}
