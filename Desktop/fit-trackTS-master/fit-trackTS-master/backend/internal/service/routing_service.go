package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNoRouteFound = errors.New("no route found")

// RouteType represents the type of route to calculate
type RouteType string

const (
	RouteTypeRoadBike RouteType = "road_bike"
	RouteTypeMTB      RouteType = "mtb"
	RouteTypeSafety   RouteType = "safety"
)

// RouteRequest represents a route finding request
type RouteRequest struct {
	StartLon  float64   `json:"start_lon" binding:"required"`
	StartLat  float64   `json:"start_lat" binding:"required"`
	EndLon    float64   `json:"end_lon" binding:"required"`
	EndLat    float64   `json:"end_lat" binding:"required"`
	RouteType RouteType `json:"route_type" binding:"required"`
}

// Validate performs basic request validation.
func (r *RouteRequest) Validate() error {
	if err := validateRouteType(r.RouteType); err != nil {
		return err
	}

	if r.StartLon == r.EndLon && r.StartLat == r.EndLat {
		return fmt.Errorf("start and end points must be different")
	}

	if r.StartLon < -180 || r.StartLon > 180 || r.EndLon < -180 || r.EndLon > 180 {
		return fmt.Errorf("invalid longitude: must be -180..180")
	}
	if r.StartLat < -90 || r.StartLat > 90 || r.EndLat < -90 || r.EndLat > 90 {
		return fmt.Errorf("invalid latitude: must be -90..90")
	}

	return nil
}

// FoundRoute represents the found route
type FoundRoute struct {
	ID               string             `json:"id"`
	StartPoint       geospatial.Point   `json:"start_point"`
	EndPoint         geospatial.Point   `json:"end_point"`
	Geometry         []geospatial.Point `json:"geometry"`
	DistanceMeters   float64            `json:"distance_meters"`
	Cost             float64            `json:"cost"`
	EstimatedTimeMin float64            `json:"estimated_time_minutes"`
	RouteType        RouteType          `json:"route_type"`
}

// RoutingService handles route finding with pgRouting
type RoutingService struct {
	dbPool      *pgxpool.Pool
	routingRepo domain.RoutingRepository
	mapMatchSvc *MapMatchingService
}

// NewRoutingService creates a new routing service
func NewRoutingService(
	dbPool *pgxpool.Pool,
	routingRepo domain.RoutingRepository,
	mapMatchSvc *MapMatchingService,
) *RoutingService {
	return &RoutingService{
		dbPool:      dbPool,
		routingRepo: routingRepo,
		mapMatchSvc: mapMatchSvc,
	}
}

// FindRoute finds the optimal route between two points using pgRouting
func (s *RoutingService) FindRoute(ctx context.Context, req *RouteRequest) (*FoundRoute, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Get nearest vertices for start and end points
	startPoint := geospatial.Point{Lon: req.StartLon, Lat: req.StartLat}
	endPoint := geospatial.Point{Lon: req.EndLon, Lat: req.EndLat}

	startVertex, err := s.findNearestVertexSnapToEdge(ctx, startPoint)
	if err != nil {
		return nil, fmt.Errorf("failed to find start vertex: %w", err)
	}

	endVertex, err := s.findNearestVertexSnapToEdge(ctx, endPoint)
	if err != nil {
		return nil, fmt.Errorf("failed to find end vertex: %w", err)
	}

	// Run Dijkstra's algorithm using pgRouting
	path, totalCost, err := s.dijkstraPath(ctx, startVertex, endVertex, req.RouteType)
	if err != nil {
		return nil, fmt.Errorf("route finding failed: %w", err)
	}

	if len(path) == 0 {
		return nil, fmt.Errorf("%w between start and end points", ErrNoRouteFound)
	}

	// Build geometry from edge IDs
	geometry, distanceMeters, err := s.buildGeometry(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to build route geometry: %w", err)
	}

	// Generate route ID
	routeID := fmt.Sprintf("route_%d_%d_%s_%d", startVertex, endVertex, req.RouteType, time.Now().Unix())

	// Estimate time (simple model by route type)
	avgSpeedKmh := 20.0
	switch req.RouteType {
	case RouteTypeRoadBike:
		avgSpeedKmh = 25.0
	case RouteTypeMTB:
		avgSpeedKmh = 15.0
	case RouteTypeSafety:
		avgSpeedKmh = 20.0
	}

	estimatedTimeMin := (distanceMeters / 1000.0) / avgSpeedKmh * 60.0

	return &FoundRoute{
		ID:               routeID,
		StartPoint:       startPoint,
		EndPoint:         endPoint,
		Geometry:         geometry,
		DistanceMeters:   distanceMeters,
		Cost:             totalCost,
		EstimatedTimeMin: estimatedTimeMin,
		RouteType:        req.RouteType,
	}, nil
}

// dijkstraPath runs Dijkstra's algorithm to find shortest path
func (s *RoutingService) dijkstraPath(ctx context.Context, startVertex, endVertex int64, routeType RouteType) ([]int64, float64, error) {
	const queryTimeout = 30 * time.Second
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	graphTable := "routing_edges_road_bike"
	switch routeType {
	case RouteTypeRoadBike:
		graphTable = "routing_edges_road_bike"
	case RouteTypeMTB:
		graphTable = "routing_edges_mtb"
	case RouteTypeSafety:
		graphTable = "routing_edges_safety"
	}

	query := fmt.Sprintf(`
		SELECT edge, agg_cost
		FROM pgr_dijkstra(
			'SELECT id::BIGINT, source::BIGINT, target::BIGINT, cost::FLOAT8 AS cost, reverse_cost::FLOAT8 AS reverse_cost FROM %s',
			$1::BIGINT,
			$2::BIGINT
		)
		WHERE edge <> -1
		ORDER BY seq
	`, graphTable)

	log.Printf("[RoutingService] Running Dijkstra from vertex %d to %d", startVertex, endVertex)

	rows, err := s.dbPool.Query(ctx, query, startVertex, endVertex)
	if err != nil {
		return nil, 0, fmt.Errorf("dijkstra query failed: %w", err)
	}
	defer rows.Close()

	var edgeIDs []int64
	var totalCost float64

	for rows.Next() {
		var edgeID int64
		var aggCost float64
		if err := rows.Scan(&edgeID, &aggCost); err != nil {
			return nil, 0, fmt.Errorf("scan error: %w", err)
		}
		edgeIDs = append(edgeIDs, edgeID)
		totalCost = aggCost
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("row iteration error: %w", err)
	}

	return edgeIDs, totalCost, nil
}

// findNearestVertex finds the nearest vertex to a given point
func (s *RoutingService) findNearestVertex(ctx context.Context, point geospatial.Point) (int64, error) {
	const queryTimeout = 10 * time.Second
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	query := `
		SELECT id
		FROM routing_vertices
		ORDER BY ST_Distance(geom::geography, ST_SetSRID(ST_Point($1, $2), 4326)::geography) ASC
		LIMIT 1
	`

	var vertexID int64
	err := s.dbPool.QueryRow(ctx, query, point.Lon, point.Lat).Scan(&vertexID)
	if err != nil {
		return 0, fmt.Errorf("vertex query failed: %w", err)
	}

	return vertexID, nil
}

func (s *RoutingService) findNearestVertexSnapToEdge(ctx context.Context, point geospatial.Point) (int64, error) {
	// MVP strategy:
	// 1) find nearest edge in a small radius (meters)
	// 2) choose the closer of its endpoints (source/target)
	// This reduces "teleport" effects vs nearest-vertex over the whole graph.

	// Try increasing radii to handle sparse graphs.
	radii := []float64{50, 150, 400, 1200, 5000}
	var lastErr error
	for _, r := range radii {
		vertexID, ok, err := s.trySnapVertexWithinRadius(ctx, point, r)
		if err != nil {
			lastErr = err
			continue
		}
		if ok {
			return vertexID, nil
		}
	}

	if lastErr != nil {
		return 0, lastErr
	}

	// Fallback: global nearest vertex
	return s.findNearestVertex(ctx, point)
}

func (s *RoutingService) trySnapVertexWithinRadius(ctx context.Context, point geospatial.Point, radiusMeters float64) (vertexID int64, ok bool, err error) {
	const queryTimeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	query := `
		WITH p AS (
			SELECT ST_SetSRID(ST_Point($1, $2), 4326)::geography AS g
		)
		SELECT
			CASE
				WHEN ST_Distance(vs.geom::geography, p.g) <= ST_Distance(vt.geom::geography, p.g)
					THEN e.source
				ELSE e.target
			END AS snapped_vertex_id
		FROM routing_edges e
		JOIN routing_vertices vs ON vs.id = e.source
		JOIN routing_vertices vt ON vt.id = e.target
		CROSS JOIN p
		WHERE e.source IS NOT NULL
			AND e.target IS NOT NULL
			AND ST_DWithin(e.geom::geography, p.g, $3)
		ORDER BY ST_Distance(e.geom::geography, p.g) ASC
		LIMIT 1
	`

	row := s.dbPool.QueryRow(ctx, query, point.Lon, point.Lat, math.Max(radiusMeters, 1))
	if scanErr := row.Scan(&vertexID); scanErr != nil {
		// no rows
		return 0, false, nil
	}

	return vertexID, true, nil
}

// buildGeometry constructs geometry from a list of edge IDs
// Returns a point array extracted from ST_AsGeoJSON in the database
func (s *RoutingService) buildGeometry(ctx context.Context, edgeIDs []int64) ([]geospatial.Point, float64, error) {
	const queryTimeout = 30 * time.Second
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	var geometry []geospatial.Point
	var totalDistance float64

	// Build a query to get all edges and extract coordinates from their geometries
	// Using ST_AsGeoJSON to get coordinates as JSON
	query := `
		SELECT
			id,
			length_meters,
			ST_AsGeoJSON(geom)::text as geojson
		FROM routing_edges
		WHERE id = ANY($1)
		ORDER BY array_position($2, id)
	`

	rows, err := s.dbPool.Query(ctx, query, edgeIDs, edgeIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query edges with geometry: %w", err)
	}
	defer rows.Close()

	var lastCoordKey string
	hasLastCoord := false

	for rows.Next() {
		var edgeID int64
		var length float64
		var geoJSONStr string

		if err := rows.Scan(&edgeID, &length, &geoJSONStr); err != nil {
			return nil, 0, fmt.Errorf("failed to scan edge geometry: %w", err)
		}

		totalDistance += length

		// Parse GeoJSON to extract coordinates
		var geoJSON map[string]interface{}
		if err := json.Unmarshal([]byte(geoJSONStr), &geoJSON); err != nil {
			log.Printf("[buildGeometry] Warning: failed to parse GeoJSON for edge %d: %v", edgeID, err)
			continue
		}

		// Extract coordinates from GeoJSON LineString
		if coordinates, ok := geoJSON["coordinates"].([]interface{}); ok {
			for _, coordPair := range coordinates {
				if pair, ok := coordPair.([]interface{}); ok && len(pair) >= 2 {
					lon, latVal := pair[0], pair[1]
					if lonF, ok := lon.(float64); ok {
						if latF, ok := latVal.(float64); ok {
							point := geospatial.Point{Lon: lonF, Lat: latF}
							coordKey := fmt.Sprintf("%.6f,%.6f", lonF, latF)
							if !hasLastCoord || lastCoordKey != coordKey {
								geometry = append(geometry, point)
								lastCoordKey = coordKey
								hasLastCoord = true
							}
						}
					}
				}
			}
		}
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating edges: %w", err)
	}

	if len(geometry) == 0 {
		log.Printf("[buildGeometry] Warning: no geometry extracted from %d edges", len(edgeIDs))
	}

	return geometry, totalDistance, nil
}

// getCostColumn returns the cost column name for the route type
func (s *RoutingService) getCostColumn(routeType RouteType) string {
	switch routeType {
	case RouteTypeRoadBike:
		return "road_bike_cost"
	case RouteTypeMTB:
		return "mtb_cost"
	case RouteTypeSafety:
		return "safety_cost"
	default:
		return "cost" // Default to generic cost
	}
}

// validateRouteType validates the route type
func validateRouteType(routeType RouteType) error {
	switch routeType {
	case RouteTypeRoadBike, RouteTypeMTB, RouteTypeSafety:
		return nil
	default:
		return fmt.Errorf("invalid route type: %s (supported: road_bike, mtb, safety)", routeType)
	}
}

// UpdateRoute optimizes an existing route (rerouting for congestion, etc.)
func (s *RoutingService) UpdateRoute(ctx context.Context, routeID string, req *RouteRequest) (*FoundRoute, error) {
	// For now, just recalculate the route
	// In a production system, you might check for traffic updates or user preferences
	log.Printf("[RoutingService] Updating route %s", routeID)
	return s.FindRoute(ctx, req)
}

// GetRouteGeometry extracts geometry from a stored route
func (s *RoutingService) GetRouteGeometry(ctx context.Context, routeID string) ([]geospatial.Point, error) {
	// This would query a routes table if we store routes
	// For now, return error - routes are transient
	return nil, fmt.Errorf("route persistence not implemented yet")
}
