package repository

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/fittrack/api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrActivityNotFound = errors.New("activity not found")

// activityRepository implements domain.ActivityRepository
type activityRepository struct {
	pool *pgxpool.Pool
}

func (r *activityRepository) GetGeometryGeoJSONByIDAndUserID(id uuid.UUID, userID uuid.UUID) ([]byte, error) {
	query := `
		SELECT COALESCE(ST_AsGeoJSON(geometry)::text, '{}')
		FROM activities
		WHERE id = $1 AND user_id = $2
	`

	ctx := context.Background()
	var geojsonText string
	err := r.pool.QueryRow(ctx, query, id, userID).Scan(&geojsonText)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrActivityNotFound
		}
		return nil, fmt.Errorf("failed to get activity geometry: %w", err)
	}

	return []byte(geojsonText), nil
}

// NewActivityRepository creates a new activity repository
func NewActivityRepository(pool *pgxpool.Pool) domain.ActivityRepository {
	return &activityRepository{pool: pool}
}

// Create creates a new activity
// Note: If geometry is empty, it will be NULL. Use CreateWithPoints to create geometry from points
func (r *activityRepository) Create(activity *domain.Activity) error {
	query := `
		INSERT INTO activities (
			id, user_id, name, sport_type, activity_date, geometry,
			distance_meters, elevation_gain_meters, elevation_loss_meters,
			duration_seconds, avg_heart_rate, max_heart_rate,
			avg_watts, max_watts, avg_speed_kmh, max_speed_kmh,
			file_type, file_path, processing_status, error_message,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, 
			CASE WHEN COALESCE($6::bytea, ''::bytea) = ''::bytea THEN ST_SetSRID(ST_LineFromText('LINESTRING EMPTY'), 4326) ELSE ST_SetSRID(ST_GeomFromWKB($6, 4326), 4326) END,
			$7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22)
	`

	log.Printf("Creating activity: geometry nil=%v len=%d", activity.Geometry == nil, len(activity.Geometry))
	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query,
		activity.ID,
		activity.UserID,
		activity.Name,
		activity.SportType,
		activity.ActivityDate,
		activity.Geometry,
		activity.DistanceMeters,
		activity.ElevationGainMeters,
		activity.ElevationLossMeters,
		activity.DurationSeconds,
		activity.AvgHeartRate,
		activity.MaxHeartRate,
		activity.AvgWatts,
		activity.MaxWatts,
		activity.AvgSpeedKmh,
		activity.MaxSpeedKmh,
		activity.FileType,
		activity.FilePath,
		activity.ProcessingStatus,
		activity.ErrorMessage,
		activity.CreatedAt,
		activity.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create activity: %w", err)
	}

	return nil
}

// GetByID retrieves an activity by ID
func (r *activityRepository) GetByID(id uuid.UUID) (*domain.Activity, error) {
	query := `
		SELECT id, user_id, name, sport_type, activity_date,
			ST_AsBinary(geometry) as geometry,
			distance_meters, elevation_gain_meters, elevation_loss_meters,
			duration_seconds, avg_heart_rate, max_heart_rate,
			avg_watts, max_watts, avg_speed_kmh, max_speed_kmh,
			file_type, file_path, processing_status, error_message,
			created_at, updated_at
		FROM activities
		WHERE id = $1
	`

	ctx := context.Background()
	var activity domain.Activity
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&activity.ID,
		&activity.UserID,
		&activity.Name,
		&activity.SportType,
		&activity.ActivityDate,
		&activity.Geometry,
		&activity.DistanceMeters,
		&activity.ElevationGainMeters,
		&activity.ElevationLossMeters,
		&activity.DurationSeconds,
		&activity.AvgHeartRate,
		&activity.MaxHeartRate,
		&activity.AvgWatts,
		&activity.MaxWatts,
		&activity.AvgSpeedKmh,
		&activity.MaxSpeedKmh,
		&activity.FileType,
		&activity.FilePath,
		&activity.ProcessingStatus,
		&activity.ErrorMessage,
		&activity.CreatedAt,
		&activity.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrActivityNotFound
		}
		return nil, fmt.Errorf("failed to get activity by id: %w", err)
	}

	return &activity, nil
}

// GetByIDAndUserID retrieves an activity by ID only if it belongs to the given user (authorization)
func (r *activityRepository) GetByIDAndUserID(id uuid.UUID, userID uuid.UUID) (*domain.Activity, error) {
	query := `
		SELECT id, user_id, name, sport_type, activity_date,
			ST_AsBinary(geometry) as geometry,
			distance_meters, elevation_gain_meters, elevation_loss_meters,
			duration_seconds, avg_heart_rate, max_heart_rate,
			avg_watts, max_watts, avg_speed_kmh, max_speed_kmh,
			file_type, file_path, processing_status, error_message,
			created_at, updated_at
		FROM activities
		WHERE id = $1 AND user_id = $2
	`

	ctx := context.Background()
	var activity domain.Activity
	err := r.pool.QueryRow(ctx, query, id, userID).Scan(
		&activity.ID,
		&activity.UserID,
		&activity.Name,
		&activity.SportType,
		&activity.ActivityDate,
		&activity.Geometry,
		&activity.DistanceMeters,
		&activity.ElevationGainMeters,
		&activity.ElevationLossMeters,
		&activity.DurationSeconds,
		&activity.AvgHeartRate,
		&activity.MaxHeartRate,
		&activity.AvgWatts,
		&activity.MaxWatts,
		&activity.AvgSpeedKmh,
		&activity.MaxSpeedKmh,
		&activity.FileType,
		&activity.FilePath,
		&activity.ProcessingStatus,
		&activity.ErrorMessage,
		&activity.CreatedAt,
		&activity.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrActivityNotFound
		}
		return nil, fmt.Errorf("failed to get activity by id and user: %w", err)
	}

	return &activity, nil
}

// GetByUserID retrieves activities by user ID with pagination
func (r *activityRepository) GetByUserID(userID uuid.UUID, limit, offset int) ([]*domain.Activity, error) {
	query := `
		SELECT id, user_id, name, sport_type, activity_date,
			ST_AsBinary(geometry) as geometry,
			distance_meters, elevation_gain_meters, elevation_loss_meters,
			duration_seconds, avg_heart_rate, max_heart_rate,
			avg_watts, max_watts, avg_speed_kmh, max_speed_kmh,
			file_type, file_path, processing_status, error_message,
			created_at, updated_at
		FROM activities
		WHERE user_id = $1
		ORDER BY activity_date DESC
		LIMIT $2 OFFSET $3
	`

	ctx := context.Background()
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get activities by user id: %w", err)
	}
	defer rows.Close()

	var activities []*domain.Activity
	for rows.Next() {
		var activity domain.Activity
		err := rows.Scan(
			&activity.ID,
			&activity.UserID,
			&activity.Name,
			&activity.SportType,
			&activity.ActivityDate,
			&activity.Geometry,
			&activity.DistanceMeters,
			&activity.ElevationGainMeters,
			&activity.ElevationLossMeters,
			&activity.DurationSeconds,
			&activity.AvgHeartRate,
			&activity.MaxHeartRate,
			&activity.AvgWatts,
			&activity.MaxWatts,
			&activity.AvgSpeedKmh,
			&activity.MaxSpeedKmh,
			&activity.FileType,
			&activity.FilePath,
			&activity.ProcessingStatus,
			&activity.ErrorMessage,
			&activity.CreatedAt,
			&activity.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan activity: %w", err)
		}
		activities = append(activities, &activity)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate activities: %w", err)
	}

	return activities, nil
}

// GetByUserIDAndSportType retrieves activities by user ID and sport type with pagination
func (r *activityRepository) GetByUserIDAndSportType(userID uuid.UUID, sportType domain.SportType, limit, offset int) ([]*domain.Activity, error) {
	query := `
		SELECT id, user_id, name, sport_type, activity_date,
			ST_AsBinary(geometry) as geometry,
			distance_meters, elevation_gain_meters, elevation_loss_meters,
			duration_seconds, avg_heart_rate, max_heart_rate,
			avg_watts, max_watts, avg_speed_kmh, max_speed_kmh,
			file_type, file_path, processing_status, error_message,
			created_at, updated_at
		FROM activities
		WHERE user_id = $1 AND sport_type = $2
		ORDER BY activity_date DESC
		LIMIT $3 OFFSET $4
	`

	ctx := context.Background()
	rows, err := r.pool.Query(ctx, query, userID, sportType, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get activities by user id and sport type: %w", err)
	}
	defer rows.Close()

	var activities []*domain.Activity
	for rows.Next() {
		var activity domain.Activity
		err := rows.Scan(
			&activity.ID,
			&activity.UserID,
			&activity.Name,
			&activity.SportType,
			&activity.ActivityDate,
			&activity.Geometry,
			&activity.DistanceMeters,
			&activity.ElevationGainMeters,
			&activity.ElevationLossMeters,
			&activity.DurationSeconds,
			&activity.AvgHeartRate,
			&activity.MaxHeartRate,
			&activity.AvgWatts,
			&activity.MaxWatts,
			&activity.AvgSpeedKmh,
			&activity.MaxSpeedKmh,
			&activity.FileType,
			&activity.FilePath,
			&activity.ProcessingStatus,
			&activity.ErrorMessage,
			&activity.CreatedAt,
			&activity.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan activity: %w", err)
		}
		activities = append(activities, &activity)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate activities: %w", err)
	}

	return activities, nil
}

// Update updates an existing activity
func (r *activityRepository) Update(activity *domain.Activity) error {
	ctx := context.Background()

	if len(activity.Geometry) == 0 {
		// Empty geometry: use LINESTRING EMPTY (ST_GeomFromWKB would fail on empty WKB)
		query := `
		UPDATE activities
		SET name = $2, sport_type = $3, activity_date = $4,
			geometry = ST_SetSRID(ST_LineFromText('LINESTRING EMPTY'), 4326),
			distance_meters = $5, elevation_gain_meters = $6, elevation_loss_meters = $7,
			duration_seconds = $8, avg_heart_rate = $9, max_heart_rate = $10,
			avg_watts = $11, max_watts = $12, avg_speed_kmh = $13, max_speed_kmh = $14,
			file_type = $15, file_path = $16, processing_status = $17, error_message = $18,
			updated_at = $19
		WHERE id = $1
		`
		_, err := r.pool.Exec(ctx, query,
			activity.ID,
			activity.Name,
			activity.SportType,
			activity.ActivityDate,
			activity.DistanceMeters,
			activity.ElevationGainMeters,
			activity.ElevationLossMeters,
			activity.DurationSeconds,
			activity.AvgHeartRate,
			activity.MaxHeartRate,
			activity.AvgWatts,
			activity.MaxWatts,
			activity.AvgSpeedKmh,
			activity.MaxSpeedKmh,
			activity.FileType,
			activity.FilePath,
			activity.ProcessingStatus,
			activity.ErrorMessage,
			activity.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to update activity: %w", err)
		}
		return nil
	}

	query := `
		UPDATE activities
		SET name = $2, sport_type = $3, activity_date = $4,
			geometry = ST_SetSRID(ST_GeomFromWKB($5, 4326), 4326),
			distance_meters = $6, elevation_gain_meters = $7, elevation_loss_meters = $8,
			duration_seconds = $9, avg_heart_rate = $10, max_heart_rate = $11,
			avg_watts = $12, max_watts = $13, avg_speed_kmh = $14, max_speed_kmh = $15,
			file_type = $16, file_path = $17, processing_status = $18, error_message = $19,
			updated_at = $20
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		activity.ID,
		activity.Name,
		activity.SportType,
		activity.ActivityDate,
		activity.Geometry,
		activity.DistanceMeters,
		activity.ElevationGainMeters,
		activity.ElevationLossMeters,
		activity.DurationSeconds,
		activity.AvgHeartRate,
		activity.MaxHeartRate,
		activity.AvgWatts,
		activity.MaxWatts,
		activity.AvgSpeedKmh,
		activity.MaxSpeedKmh,
		activity.FileType,
		activity.FilePath,
		activity.ProcessingStatus,
		activity.ErrorMessage,
		activity.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update activity: %w", err)
	}
	return nil
}

// Delete deletes an activity by ID
func (r *activityRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM activities WHERE id = $1`

	ctx := context.Background()
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete activity: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrActivityNotFound
	}

	return nil
}

// CountByUserID counts activities by user ID
func (r *activityRepository) CountByUserID(userID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM activities WHERE user_id = $1`

	ctx := context.Background()
	var count int
	err := r.pool.QueryRow(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count activities: %w", err)
	}

	return count, nil
}
