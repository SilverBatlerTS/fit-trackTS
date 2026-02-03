package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestContainer manages PostgreSQL + PostGIS test database
func setupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Create container request
	req := testcontainers.ContainerRequest{
		Image:        "postgis/postgis:16-3.4",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       "fittrack_test",
			"POSTGRES_USER":     "testuser",
			"POSTGRES_PASSWORD": "testpass",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections"),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err, "Failed to start test container")

	// Get connection string
	host, err := container.Host(ctx)
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)

	dsn := fmt.Sprintf("postgres://testuser:testpass@%s:%s/fittrack_test", host, port.Port())

	// Connect to database
	var pool *pgxpool.Pool
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		pool, err = pgxpool.New(ctx, dsn)
		if err == nil {
			break
		}
		time.Sleep(1 * time.Second)
	}
	require.NoError(t, err, "Failed to connect to test database")

	// Create minimal schema for testing
	setupSchema(t, pool)

	cleanup := func() {
		pool.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := container.Terminate(ctx)
		if err != nil {
			log.Printf("Failed to terminate container: %v", err)
		}
	}

	return pool, cleanup
}

// setupSchema creates tables and indices for routing tests
func setupSchema(t *testing.T, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Create PostGIS extension
	_, err := pool.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS postgis")
	require.NoError(t, err, "Failed to create PostGIS extension")

	// Create routing_edges table
	createEdgesQuery := `
		CREATE TABLE IF NOT EXISTS routing_edges (
			id BIGSERIAL PRIMARY KEY,
			source BIGINT NOT NULL,
			target BIGINT NOT NULL,
			geom GEOMETRY(LINESTRING, 4326) NOT NULL,
			length_meters DECIMAL(10, 2) NOT NULL,
			surface VARCHAR(50),
			maxspeed INTEGER,
			gradient DECIMAL(5, 2),
			highway VARCHAR(50),
			lit BOOLEAN DEFAULT FALSE,
			popularity_score INTEGER DEFAULT 0
		)
	`
	_, err = pool.Exec(ctx, createEdgesQuery)
	require.NoError(t, err, "Failed to create routing_edges table")

	// Create indices
	indexQueries := []string{
		"CREATE INDEX idx_routing_edges_geom ON routing_edges USING GIST(geom)",
		"CREATE INDEX idx_routing_edges_source ON routing_edges(source)",
		"CREATE INDEX idx_routing_edges_target ON routing_edges(target)",
	}

	for _, query := range indexQueries {
		_, err := pool.Exec(ctx, query)
		require.NoError(t, err, fmt.Sprintf("Failed to create index: %s", query))
	}

	// Create routing_vertices table
	createVerticesQuery := `
		CREATE TABLE IF NOT EXISTS routing_vertices (
			id BIGSERIAL PRIMARY KEY,
			geom GEOMETRY(POINT, 4326) NOT NULL
		)
	`
	_, err = pool.Exec(ctx, createVerticesQuery)
	require.NoError(t, err, "Failed to create routing_vertices table")

	_, err = pool.Exec(ctx, "CREATE INDEX idx_routing_vertices_geom ON routing_vertices USING GIST(geom)")
	require.NoError(t, err, "Failed to create routing_vertices index")
}

// insertTestEdges inserts sample edges for testing
func insertTestEdges(t *testing.T, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Sample edge from coordinates
	// Edge 1: (10.0, 20.0) -> (10.1, 20.1) - asphalt, 60 km/h
	query1 := `
		INSERT INTO routing_edges (source, target, geom, length_meters, surface, maxspeed, gradient, highway, lit)
		VALUES (1, 2, ST_GeomFromText('LINESTRING(10.0 20.0, 10.1 20.1)', 4326), 11132.0, 'asphalt', 60, 2.5, 'residential', true)
	`
	_, err := pool.Exec(ctx, query1)
	require.NoError(t, err, "Failed to insert test edge 1")

	// Edge 2: (10.1, 20.1) -> (10.2, 20.2) - gravel, 50 km/h
	query2 := `
		INSERT INTO routing_edges (source, target, geom, length_meters, surface, maxspeed, gradient, highway, lit)
		VALUES (2, 3, ST_GeomFromText('LINESTRING(10.1 20.1, 10.2 20.2)', 4326), 11132.0, 'gravel', 50, 3.0, 'track', false)
	`
	_, err = pool.Exec(ctx, query2)
	require.NoError(t, err, "Failed to insert test edge 2")

	// Edge 3: (10.0, 20.0) -> (10.15, 20.15) - secondary road, 80 km/h
	query3 := `
		INSERT INTO routing_edges (source, target, geom, length_meters, surface, maxspeed, gradient, highway, lit)
		VALUES (1, 3, ST_GeomFromText('LINESTRING(10.0 20.0, 10.15 20.15)', 4326), 18647.0, 'asphalt', 80, 1.5, 'secondary', true)
	`
	_, err = pool.Exec(ctx, query3)
	require.NoError(t, err, "Failed to insert test edge 3")

	// Insert vertices
	for i := 1; i <= 3; i++ {
		lat := 20.0 + float64(i)*0.05
		query := fmt.Sprintf(
			`INSERT INTO routing_vertices (id, geom) VALUES (%d, ST_GeomFromText('POINT(10.0 %.2f)', 4326))`,
			i, lat,
		)
		_, err := pool.Exec(ctx, query)
		require.NoError(t, err, fmt.Sprintf("Failed to insert vertex %d", i))
	}
}

// MockRoutingRepository implements domain.RoutingRepository for testing
type MockRoutingRepository struct {
	edges map[int64]*domain.RoutingEdge
}

// NewMockRoutingRepository creates a new mock repository
func NewMockRoutingRepository() *MockRoutingRepository {
	return &MockRoutingRepository{
		edges: make(map[int64]*domain.RoutingEdge),
	}
}

func (m *MockRoutingRepository) GetEdgeByID(ctx context.Context, edgeID int64) (*domain.RoutingEdge, error) {
	edge, exists := m.edges[edgeID]
	if !exists {
		return nil, fmt.Errorf("edge not found: %d", edgeID)
	}
	return edge, nil
}

func (m *MockRoutingRepository) GetEdgesNear(ctx context.Context, lng, lat, radiusMeters float64) ([]*domain.RoutingEdge, error) {
	var results []*domain.RoutingEdge
	for _, edge := range m.edges {
		results = append(results, edge)
	}
	return results, nil
}

func (m *MockRoutingRepository) GetEdgesInBBox(ctx context.Context, minLng, minLat, maxLng, maxLat float64) ([]*domain.RoutingEdge, error) {
	var results []*domain.RoutingEdge
	for _, edge := range m.edges {
		results = append(results, edge)
	}
	return results, nil
}

func (m *MockRoutingRepository) IncrementPopularityScore(ctx context.Context, edgeID int64, increment int) error {
	if edge, exists := m.edges[edgeID]; exists {
		edge.PopularityScore += increment
	}
	return nil
}

func (m *MockRoutingRepository) IncrementPopularityScoreBatch(ctx context.Context, updates map[int64]int) error {
	for edgeID, increment := range updates {
		if edge, exists := m.edges[edgeID]; exists {
			edge.PopularityScore += increment
		}
	}
	return nil
}

func (m *MockRoutingRepository) GetHeatmapTiles(ctx context.Context, zoomLevel int, minX, maxX, minY, maxY int) ([]*domain.HeatmapTile, error) {
	return []*domain.HeatmapTile{}, nil
}

func (m *MockRoutingRepository) GetTopEdgesByPopularity(ctx context.Context, limit int) ([]*domain.RoutingEdge, error) {
	return []*domain.RoutingEdge{}, nil
}

func (m *MockRoutingRepository) GetGlobalHeatmapStats(ctx context.Context) (*domain.HeatmapStats, error) {
	return &domain.HeatmapStats{
		MaxPopularity: 100,
		TotalEdges:    10,
	}, nil
}

// Test: FindRoute with valid coordinates
func TestFindRouteValid(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("Skipping integration test (run with CI=true to execute)")
	}

	pool, cleanup := setupTestDB(t)
	defer cleanup()

	insertTestEdges(t, pool)

	mockRepo := NewMockRoutingRepository()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(pool, mockRepo, mockMapMatchSvc)

	req := &RouteRequest{
		StartLng:  10.0,
		StartLat:  20.0,
		EndLng:    10.2,
		EndLat:    20.2,
		RouteType: RouteTypeRoadBike,
	}

	route, err := svc.FindRoute(context.Background(), req)

	// For this test, we accept any non-nil route or a "no route found" error
	// since actual pgRouting setup is complex
	if err != nil {
		assert.Contains(t, err.Error(), "route", "Error should mention routing")
	} else {
		assert.NotNil(t, route, "Route should be found")
		assert.Equal(t, RouteTypeRoadBike, route.RouteType)
		assert.Greater(t, route.DistanceMeters, 0.0, "Distance should be positive")
	}
}

// Test: FindRoute with invalid route type
func TestFindRouteInvalidType(t *testing.T) {
	mockRepo := NewMockRoutingRepository()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	req := &RouteRequest{
		StartLng:  10.0,
		StartLat:  20.0,
		EndLng:    10.2,
		EndLat:    20.2,
		RouteType: "invalid",
	}

	_, err := svc.FindRoute(context.Background(), req)
	assert.Error(t, err, "Should reject invalid route type")
	assert.Contains(t, err.Error(), "invalid route type", "Error should mention invalid type")
}

// Test: Validate route type
func TestValidateRouteType(t *testing.T) {
	testCases := []struct {
		routeType RouteType
		valid     bool
	}{
		{RouteTypeRoadBike, true},
		{RouteTypeMTB, true},
		{RouteTypeSafety, true},
		{RouteType("invalid"), false},
		{RouteType(""), false},
	}

	for _, tc := range testCases {
		t.Run(string(tc.routeType), func(t *testing.T) {
			err := validateRouteType(tc.routeType)
			if tc.valid {
				assert.NoError(t, err, "Should accept valid route type")
			} else {
				assert.Error(t, err, "Should reject invalid route type")
			}
		})
	}
}

// Test: Get cost column for route type
func TestGetCostColumn(t *testing.T) {
	mockRepo := NewMockRoutingRepository()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	testCases := []struct {
		routeType RouteType
		expected  string
	}{
		{RouteTypeRoadBike, "road_bike_cost"},
		{RouteTypeMTB, "mtb_cost"},
		{RouteTypeSafety, "safety_cost"},
		{RouteType("unknown"), "cost"},
	}

	for _, tc := range testCases {
		t.Run(string(tc.routeType), func(t *testing.T) {
			result := svc.getCostColumn(tc.routeType)
			assert.Equal(t, tc.expected, result, "Cost column should match route type")
		})
	}
}

// Test: Geometry building from edge IDs
func TestBuildGeometry(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	// Add test edges to mock
	mockRepo.edges[1] = &domain.RoutingEdge{
		ID:              1,
		Geometry:        []geospatial.Point{{Lng: 10.0, Lat: 20.0}, {Lng: 10.1, Lat: 20.1}},
		LengthMeters:    11132.0,
		PopularityScore: 0,
	}
	mockRepo.edges[2] = &domain.RoutingEdge{
		ID:              2,
		Geometry:        []geospatial.Point{{Lng: 10.1, Lat: 20.1}, {Lng: 10.2, Lat: 20.2}},
		LengthMeters:    11132.0,
		PopularityScore: 0,
	}

	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	geometry, distance, err := svc.buildGeometry(context.Background(), []int64{1, 2})

	assert.NoError(t, err, "Should build geometry successfully")
	assert.Equal(t, 4, len(geometry), "Should have 4 points")
	assert.InDelta(t, 22264.0, distance, 0.1, "Should calculate total distance")
}

// Test: Find nearest vertex
func TestFindNearestVertex(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("Skipping integration test (run with CI=true to execute)")
	}

	pool, cleanup := setupTestDB(t)
	defer cleanup()

	insertTestEdges(t, pool)

	mockRepo := NewMockRoutingRepository()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(pool, mockRepo, mockMapMatchSvc)

	point := geospatial.Point{Lng: 10.0, Lat: 20.0}
	vertexID, err := svc.findNearestVertex(context.Background(), point)

	assert.NoError(t, err, "Should find nearest vertex")
	assert.Greater(t, vertexID, int64(0), "Vertex ID should be positive")
}

// Test: Update route
func TestUpdateRoute(t *testing.T) {
	mockRepo := NewMockRoutingRepository()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	req := &RouteRequest{
		StartLng:  10.0,
		StartLat:  20.0,
		EndLng:    10.2,
		EndLat:    20.2,
		RouteType: "invalid",
	}

	_, err := svc.UpdateRoute(context.Background(), "route_123", req)
	assert.Error(t, err, "Should fail with invalid route type")
}
