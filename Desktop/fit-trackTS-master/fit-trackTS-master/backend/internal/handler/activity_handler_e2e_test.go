package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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

// InMemActivityRepo for testing - simple in-memory implementation
type InMemActivityRepo struct {
	mu        sync.RWMutex
	nextID    int64
	activities map[uuid.UUID]*domain.Activity
}

func NewInMemActivityRepo() *InMemActivityRepo {
	return &InMemActivityRepo{
		activities: make(map[uuid.UUID]*domain.Activity),
	}
}

func (r *InMemActivityRepo) Create(activity *domain.Activity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.activities[activity.ID] = activity
	return nil
}

func (r *InMemActivityRepo) GetByID(id uuid.UUID) (*domain.Activity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.activities[id]
	if !ok {
		return nil, fmt.Errorf("activity not found")
	}
	return a, nil
}

func (r *InMemActivityRepo) GetByIDAndUserID(id, userID uuid.UUID) (*domain.Activity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.activities[id]
	if !ok || a.UserID != userID {
		return nil, fmt.Errorf("activity not found")
	}
	return a, nil
}

func (r *InMemActivityRepo) GetByUserID(userID uuid.UUID, limit, offset int) ([]*domain.Activity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var activities []*domain.Activity
	count := 0
	for _, a := range r.activities {
		if a.UserID == userID {
			if count >= offset && (limit <= 0 || count < offset+limit) {
				activities = append(activities, a)
			}
			count++
		}
	}
	return activities, nil
}

func (r *InMemActivityRepo) GetByUserIDAndSportType(userID uuid.UUID, sportType domain.SportType, limit, offset int) ([]*domain.Activity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var activities []*domain.Activity
	count := 0
	for _, a := range r.activities {
		if a.UserID == userID && a.SportType == sportType {
			if count >= offset && (limit <= 0 || count < offset+limit) {
				activities = append(activities, a)
			}
			count++
		}
	}
	return activities, nil
}

func (r *InMemActivityRepo) Update(activity *domain.Activity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.activities[activity.ID]; !ok {
		return fmt.Errorf("activity not found")
	}
	r.activities[activity.ID] = activity
	return nil
}

func (r *InMemActivityRepo) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.activities, id)
	return nil
}

func (r *InMemActivityRepo) CountByUserID(userID uuid.UUID) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	count := 0
	for _, a := range r.activities {
		if a.UserID == userID {
			count++
		}
	}
	return count, nil
}

// TestActivityService_UploadAndProcess tests the full activity upload flow
func TestActivityService_UploadAndProcess(t *testing.T) {
	activityRepo := NewInMemActivityRepo()
	activitySvc := service.NewActivityService(activityRepo, "/tmp")

	userID := uuid.New()

	// Create a minimal GPX file content
	gpxContent := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <name>Test Track</name>
    <trkseg>
      <trkpt lat="51.5074" lon="-0.1278">
        <ele>0</ele>
        <time>2024-01-01T12:00:00Z</time>
      </trkpt>
      <trkpt lat="51.5075" lon="-0.1279">
        <ele>5</ele>
        <time>2024-01-01T12:01:00Z</time>
      </trkpt>
      <trkpt lat="51.5076" lon="-0.1280">
        <ele>10</ele>
        <time>2024-01-01T12:02:00Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	req := &service.UploadRequest{
		UserID:   userID,
		FileData: []byte(gpxContent),
		FileName: "test.gpx",
		FileType: "gpx",
	}

	resp, err := activitySvc.UploadActivity(req)
	require.NoError(t, err)
	assert.Equal(t, domain.ProcessingStatusPending, resp.Status)
	assert.NotNil(t, resp.ActivityID)

	// Verify activity was created
	activity, err := activityRepo.GetByID(resp.ActivityID)
	require.NoError(t, err)
	assert.Equal(t, userID, activity.UserID)
	assert.Equal(t, "test.gpx", activity.Name)
}

// TestActivityHandler_Get_Authorization tests that users can't access other users' activities
func TestActivityHandler_Get_Authorization(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode (requires Docker)")
	}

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
	defer pgContainer.Terminate(ctx)

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)
	defer pool.Close()

	// Setup database schema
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

	// Create users
	userRepo := repository.NewUserRepository(pool)
	now := time.Now()
	user1 := &domain.User{
		ID:           uuid.New(),
		Email:        "user1@test.com",
		PasswordHash: "hash",
		Username:     "user1",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	user2 := &domain.User{
		ID:           uuid.New(),
		Email:        "user2@test.com",
		PasswordHash: "hash",
		Username:     "user2",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, userRepo.Create(user1))
	require.NoError(t, userRepo.Create(user2))

	// Create activity for user1
	activityRepo := repository.NewActivityRepository(pool)
	activityID := uuid.New()
	activity := &domain.Activity{
		ID:               activityID,
		UserID:           user1.ID,
		Name:             "User1 Activity",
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

	// Setup handler with real ActivityService
	activitySvc := service.NewActivityService(activityRepo, "/tmp")
	jwtMgr := jwt.NewManager("test-access-secret", "test-refresh-secret", 15*time.Minute, 24*time.Hour)
	activityHandler := NewActivityHandler(activitySvc)

	// JWT for user2 (not the owner)
	token, err := jwtMgr.GenerateAccessToken(user2.ID.String(), user2.Username)
	require.NoError(t, err)

	// Setup Gin router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	api := router.Group("/api/v1")
	api.Use(middleware.Auth(jwtMgr))
	api.GET("/activities/:id", activityHandler.Get)

	// Test: user2 trying to access user1's activity should get 404
	req := httptest.NewRequest(http.MethodGet, "/api/v1/activities/"+activityID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.True(t, strings.Contains(rec.Body.String(), "activity not found") ||
		strings.Contains(rec.Body.String(), "not found"))
}

// TestActivityHandler_UploadFlow tests the upload and parsing flow
func TestActivityHandler_UploadFlow(t *testing.T) {
	activityRepo := NewInMemActivityRepo()
	activitySvc := service.NewActivityService(activityRepo, "/tmp")
	jwtMgr := jwt.NewManager("test-access-secret", "test-refresh-secret", 15*time.Minute, 24*time.Hour)
	activityHandler := NewActivityHandler(activitySvc)

	userID := uuid.New()
	token, err := jwtMgr.GenerateAccessToken(userID.String(), "testuser")
	require.NoError(t, err)

	// Setup router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	api := router.Group("/api/v1")
	api.Use(middleware.Auth(jwtMgr))
	api.POST("/activities/upload", activityHandler.Upload)

	// Create GPX file for upload
	gpxContent := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <name>Test Track</name>
    <trkseg>
      <trkpt lat="51.5074" lon="-0.1278"><time>2024-01-01T12:00:00Z</time></trkpt>
      <trkpt lat="51.5075" lon="-0.1279"><time>2024-01-01T12:01:00Z</time></trkpt>
    </trkseg>
  </trk>
</gpx>`

	body := "--boundary\r\n"
	body += "Content-Disposition: form-data; name=\"file\"; filename=\"test.gpx\"\r\n"
	body += "Content-Type: application/gpx+xml\r\n\r\n"
	body += gpxContent + "\r\n"
	body += "--boundary--\r\n"

	req := httptest.NewRequest(http.MethodPost, "/api/v1/activities/upload", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=boundary")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusAccepted, rec.Code)
}
