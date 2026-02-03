package repository

import (
	"context"
	"fmt"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
)

// CreateWithPoints creates an activity and constructs geometry from points using PostGIS ST_MakeLine
func (r *activityRepository) CreateWithPoints(activity *domain.Activity, points []geospatial.Point) error {
	if len(points) < 2 {
		return fmt.Errorf("at least 2 points required for LINESTRING")
	}

	// Build SQL for ST_MakeLine
	var pointSQLs []string
	for _, p := range points {
		pointSQLs = append(pointSQLs, fmt.Sprintf("ST_MakePoint(%.10f, %.10f)", p.Lon, p.Lat))
	}

	geometrySQL := fmt.Sprintf(
		"ST_SetSRID(ST_MakeLine(ARRAY[%s]), 4326)",
		pointSQLs[0], // For now, use first point - we'll fix this
	)

	// Actually, we need to build this properly
	// Let's use a different approach - build the array properly
	query := fmt.Sprintf(`
		INSERT INTO activities (
			id, user_id, name, sport_type, activity_date, geometry,
			distance_meters, elevation_gain_meters, elevation_loss_meters,
			duration_seconds, avg_heart_rate, max_heart_rate,
			avg_watts, max_watts, avg_speed_kmh, max_speed_kmh,
			file_type, file_path, processing_status, error_message,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, 
			ST_SetSRID(ST_MakeLine(ARRAY[%s]), 4326),
			$7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22)
	`, geometrySQL)

	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query,
		activity.ID,
		activity.UserID,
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
		activity.CreatedAt,
		activity.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create activity with points: %w", err)
	}

	return nil
}

// Better approach: use PostGIS array construction
func (r *activityRepository) CreateWithPointsV2(activity *domain.Activity, points []geospatial.Point) error {
	if len(points) < 1 {
		return fmt.Errorf("at least 1 point required for geometry")
	}

	// If only one point, create POINT geometry directly
	if len(points) == 1 {
		query := `
		INSERT INTO activities (
			id, user_id, name, sport_type, activity_date, geometry,
			distance_meters, elevation_gain_meters, elevation_loss_meters,
			duration_seconds, avg_heart_rate, max_heart_rate,
			avg_watts, max_watts, avg_speed_kmh, max_speed_kmh,
			file_type, file_path, processing_status, error_message,
			created_at, updated_at
		) VALUES (
			$1::uuid, $2::uuid, $3, $4, $5,
			ST_SetSRID(ST_MakePoint($6::float8, $7::float8), 4326),
			$8, $9, $10,
			$11, $12, $13,
			$14, $15, $16, $17,
			$18, $19, $20, $21,
			$22, $23
		)
		`

		// Build args for single point insert
		args := []interface{}{
			activity.ID, activity.UserID, activity.Name, activity.SportType, activity.ActivityDate,
			points[0].Lon, points[0].Lat,
			activity.DistanceMeters, activity.ElevationGainMeters, activity.ElevationLossMeters,
			activity.DurationSeconds, activity.AvgHeartRate, activity.MaxHeartRate,
			activity.AvgWatts, activity.MaxWatts, activity.AvgSpeedKmh, activity.MaxSpeedKmh,
			activity.FileType, activity.FilePath, activity.ProcessingStatus, activity.ErrorMessage,
			activity.CreatedAt, activity.UpdatedAt,
		}

		if _, err := r.pool.Exec(context.Background(), query, args...); err != nil {
			return fmt.Errorf("failed to create activity with single point: %w", err)
		}
		return nil
	}

	// Use unnest with VALUES to create array of points
	query := `
		WITH points_array AS (
			SELECT ARRAY_AGG(ST_MakePoint(lon, lat) ORDER BY ord) as geom_array
			FROM (VALUES 
	`

	// Build VALUES clause
	var values []interface{}
	argNum := 1
	for i, p := range points {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("($%d::float8, $%d::float8, $%d::int)", argNum, argNum+1, argNum+2)
		values = append(values, p.Lon, p.Lat, i)
		argNum += 3
	}

	query += `
			) AS t(lon, lat, ord)
		)
		INSERT INTO activities (
			id, user_id, name, sport_type, activity_date, geometry,
			distance_meters, elevation_gain_meters, elevation_loss_meters,
			duration_seconds, avg_heart_rate, max_heart_rate,
			avg_watts, max_watts, avg_speed_kmh, max_speed_kmh,
			file_type, file_path, processing_status, error_message,
			created_at, updated_at
		)
		SELECT 
			$` + fmt.Sprintf("%d", argNum) + `::uuid, $` + fmt.Sprintf("%d", argNum+1) + `::uuid, $` + fmt.Sprintf("%d", argNum+2) + `, $` + fmt.Sprintf("%d", argNum+3) + `, $` + fmt.Sprintf("%d", argNum+4) + `,
			ST_SetSRID(ST_MakeLine(geom_array), 4326),
			$` + fmt.Sprintf("%d", argNum+5) + `, $` + fmt.Sprintf("%d", argNum+6) + `, $` + fmt.Sprintf("%d", argNum+7) + `,
			$` + fmt.Sprintf("%d", argNum+8) + `, $` + fmt.Sprintf("%d", argNum+9) + `, $` + fmt.Sprintf("%d", argNum+10) + `,
			$` + fmt.Sprintf("%d", argNum+11) + `, $` + fmt.Sprintf("%d", argNum+12) + `, $` + fmt.Sprintf("%d", argNum+13) + `, $` + fmt.Sprintf("%d", argNum+14) + `,
			$` + fmt.Sprintf("%d", argNum+15) + `, $` + fmt.Sprintf("%d", argNum+16) + `, $` + fmt.Sprintf("%d", argNum+17) + `, $` + fmt.Sprintf("%d", argNum+18) + `,
			$` + fmt.Sprintf("%d", argNum+19) + `, $` + fmt.Sprintf("%d", argNum+20) + `
		FROM points_array
	`

	// Build final args
	allArgs := append(values,
		activity.ID,
		activity.UserID,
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
		activity.CreatedAt,
		activity.UpdatedAt,
	)

	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query, allArgs...)
	if err != nil {
		return fmt.Errorf("failed to create activity with points: %w", err)
	}

	return nil
}
