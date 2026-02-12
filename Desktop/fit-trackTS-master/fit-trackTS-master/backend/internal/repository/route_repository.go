package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/fittrack/api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NOTE: Route repository is prepared for Phase 5 (Smart Route Builder)
// The routes table will be created in a future migration
// This implementation is ready but will not work until the table exists

var ErrRouteNotFound = errors.New("route not found")

// routeRepository implements domain.RouteRepository
type routeRepository struct {
	pool *pgxpool.Pool
}

// NewRouteRepository creates a new route repository
func NewRouteRepository(pool *pgxpool.Pool) domain.RouteRepository {
	return &routeRepository{pool: pool}
}

// Create creates a new route
func (r *routeRepository) Create(route *domain.Route) error {
	query := `
		INSERT INTO routes (id, user_id, name, route_type, start_point, end_point, geometry, distance_meters, created_at, updated_at)
		VALUES ($1, $2, $3, $4, ST_SetSRID(ST_MakePoint($5, $6), 4326), ST_SetSRID(ST_MakePoint($7, $8), 4326),
			ST_SetSRID(ST_GeomFromWKB($9, 4326), 4326), $10, $11, $12)
	`

	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query,
		route.ID,
		route.UserID,
		route.Name,
		route.RouteType,
		route.StartPoint[0], // lon
		route.StartPoint[1], // lat
		route.EndPoint[0],   // lon
		route.EndPoint[1],   // lat
		route.Geometry,
		route.DistanceMeters,
		route.CreatedAt,
		route.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create route: %w", err)
	}

	return nil
}

// GetByID retrieves a route by ID
func (r *routeRepository) GetByID(id uuid.UUID) (*domain.Route, error) {
	query := `
		SELECT id, user_id, name, route_type,
			ST_X(start_point) as start_lon, ST_Y(start_point) as start_lat,
			ST_X(end_point) as end_lon, ST_Y(end_point) as end_lat,
			ST_AsBinary(geometry) as geometry,
			distance_meters, created_at, updated_at
		FROM routes
		WHERE id = $1
	`

	ctx := context.Background()
	var route domain.Route
	var startLon, startLat, endLon, endLat float64
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&route.ID,
		&route.UserID,
		&route.Name,
		&route.RouteType,
		&startLon,
		&startLat,
		&endLon,
		&endLat,
		&route.Geometry,
		&route.DistanceMeters,
		&route.CreatedAt,
		&route.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRouteNotFound
		}
		return nil, fmt.Errorf("failed to get route by id: %w", err)
	}

	route.StartPoint = []float64{startLon, startLat}
	route.EndPoint = []float64{endLon, endLat}

	return &route, nil
}

// GetByUserID retrieves routes by user ID with pagination
func (r *routeRepository) GetByUserID(userID uuid.UUID, limit, offset int) ([]*domain.Route, error) {
	query := `
		SELECT id, user_id, name, route_type,
			ST_X(start_point) as start_lon, ST_Y(start_point) as start_lat,
			ST_X(end_point) as end_lon, ST_Y(end_point) as end_lat,
			ST_AsBinary(geometry) as geometry,
			distance_meters, created_at, updated_at
		FROM routes
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	ctx := context.Background()
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get routes by user id: %w", err)
	}
	defer rows.Close()

	var routes []*domain.Route
	for rows.Next() {
		var route domain.Route
		var startLon, startLat, endLon, endLat float64
		err := rows.Scan(
			&route.ID,
			&route.UserID,
			&route.Name,
			&route.RouteType,
			&startLon,
			&startLat,
			&endLon,
			&endLat,
			&route.Geometry,
			&route.DistanceMeters,
			&route.CreatedAt,
			&route.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route: %w", err)
		}
		route.StartPoint = []float64{startLon, startLat}
		route.EndPoint = []float64{endLon, endLat}
		routes = append(routes, &route)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate routes: %w", err)
	}

	return routes, nil
}

// Update updates an existing route
func (r *routeRepository) Update(route *domain.Route) error {
	query := `
		UPDATE routes
		SET name = $2, route_type = $3,
			start_point = ST_SetSRID(ST_MakePoint($4, $5), 4326),
			end_point = ST_SetSRID(ST_MakePoint($6, $7), 4326),
			geometry = ST_SetSRID(ST_GeomFromWKB($8, 4326), 4326),
			distance_meters = $9, updated_at = $10
		WHERE id = $1
	`

	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query,
		route.ID,
		route.Name,
		route.RouteType,
		route.StartPoint[0],
		route.StartPoint[1],
		route.EndPoint[0],
		route.EndPoint[1],
		route.Geometry,
		route.DistanceMeters,
		route.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update route: %w", err)
	}

	return nil
}

// Delete deletes a route by ID
func (r *routeRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM routes WHERE id = $1`

	ctx := context.Background()
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete route: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrRouteNotFound
	}

	return nil
}
