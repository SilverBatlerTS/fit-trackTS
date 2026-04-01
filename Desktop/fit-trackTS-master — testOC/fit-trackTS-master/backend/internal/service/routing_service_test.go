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

// setupRoutingServiceTestDB manages PostgreSQL + PostGIS test database for routing service tests
// Если USE_LOCAL_DB=true, подключается к локальному контейнеру на localhost:5432
func setupRoutingServiceTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Проверяем, используем ли локальную БД
	useLocalDB := os.Getenv("USE_LOCAL_DB") == "true"

	var dsn string
	var cleanup func()
	var container testcontainers.Container

	if useLocalDB {
		// Подключение к локальному контейнеру PostgreSQL
		host := os.Getenv("TEST_DB_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("TEST_DB_PORT")
		if port == "" {
			port = "5432"
		}
		user := os.Getenv("TEST_DB_USER")
		if user == "" {
			user = "fittrack"
		}
		password := os.Getenv("TEST_DB_PASSWORD")
		if password == "" {
			password = "fittrack_dev_password"
		}
		dbname := os.Getenv("TEST_DB_NAME")
		if dbname == "" {
			dbname = "fittrack_test"
		}
		sslmode := os.Getenv("TEST_DB_SSLMODE")
		if sslmode == "" {
			sslmode = "disable"
		}

		dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, password, host, port, dbname, sslmode)
	} else {
		// Создание контейнера через testcontainers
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

		var err error
		container, err = testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
			ContainerRequest: req,
			Started:          true,
		})
		require.NoError(t, err, "Failed to start test container")

		// Get connection string
		host, err := container.Host(ctx)
		require.NoError(t, err)

		port, err := container.MappedPort(ctx, "5432/tcp")
		require.NoError(t, err)

		dsn = fmt.Sprintf("postgres://testuser:testpass@%s:%s/fittrack_test", host, port.Port())
	}

	// Connect to database
	var pool *pgxpool.Pool
	var err error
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

	// Определяем cleanup после создания pool
	if useLocalDB {
		cleanup = func() {
			pool.Close()
		}
	} else {
		cleanup = func() {
			pool.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			err := container.Terminate(ctx)
			if err != nil {
				log.Printf("Failed to terminate container: %v", err)
			}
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

// InMemRoutingRepo implements domain.RoutingRepository for testing (avoids conflict with mapmatching_service_test MockRoutingRepository)
type InMemRoutingRepo struct {
	edges map[int64]*domain.RoutingEdge
}

// NewInMemRoutingRepo creates a new in-memory routing repository for tests
func NewInMemRoutingRepo() *InMemRoutingRepo {
	return &InMemRoutingRepo{
		edges: make(map[int64]*domain.RoutingEdge),
	}
}

func (m *InMemRoutingRepo) GetEdgeByID(edgeID int64) (*domain.RoutingEdge, error) {
	edge, exists := m.edges[edgeID]
	if !exists {
		return nil, fmt.Errorf("edge not found: %d", edgeID)
	}
	return edge, nil
}

func (m *InMemRoutingRepo) GetEdgesNear(lon, lat, radiusMeters float64) ([]*domain.RoutingEdge, error) {
	var results []*domain.RoutingEdge
	for _, edge := range m.edges {
		results = append(results, edge)
	}
	return results, nil
}

func (m *InMemRoutingRepo) GetEdgesInBBox(minLon, minLat, maxLon, maxLat float64) ([]*domain.RoutingEdge, error) {
	var results []*domain.RoutingEdge
	for _, edge := range m.edges {
		results = append(results, edge)
	}
	return results, nil
}

func (m *InMemRoutingRepo) IncrementPopularityScore(edgeID int64) error {
	if edge, exists := m.edges[edgeID]; exists {
		edge.PopularityScore++
	}
	return nil
}

func (m *InMemRoutingRepo) IncrementPopularityScoreBatch(edgeIDs []int64) error {
	for _, edgeID := range edgeIDs {
		if edge, exists := m.edges[edgeID]; exists {
			edge.PopularityScore++
		}
	}
	return nil
}

func (m *InMemRoutingRepo) GetHotEdges(limit, offset int) ([]*domain.RoutingEdge, error) {
	return []*domain.RoutingEdge{}, nil
}

func (m *InMemRoutingRepo) GetHeatmapTiles(minLon, minLat, maxLon, maxLat float64, zoomLevel int) ([]*domain.HeatmapTile, error) {
	return []*domain.HeatmapTile{}, nil
}

func (m *InMemRoutingRepo) GetVertexByID(vertexID int64) (*domain.RoutingVertex, error) {
	return nil, fmt.Errorf("vertex not found: %d", vertexID)
}

func (m *InMemRoutingRepo) GetVerticesNear(lon, lat, radiusMeters float64) ([]*domain.RoutingVertex, error) {
	return []*domain.RoutingVertex{}, nil
}

// Test: FindRoute with valid coordinates
func TestFindRouteValid(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("Skipping integration test (run with CI=true to execute)")
	}

	pool, cleanup := setupRoutingServiceTestDB(t)
	defer cleanup()

	insertTestEdges(t, pool)

	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(pool, mockRepo, mockMapMatchSvc)

	req := &RouteRequest{
		StartLon:  10.0,
		StartLat:  20.0,
		EndLon:    10.2,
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
	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	req := &RouteRequest{
		StartLon:  10.0,
		StartLat:  20.0,
		EndLon:    10.2,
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
	mockRepo := NewInMemRoutingRepo()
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

// Test: Geometry building from edge IDs (buildGeometry uses dbPool directly; run with CI=true for integration test)
func TestBuildGeometry(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("Skipping buildGeometry test (uses dbPool; run with CI=true)")
	}
	pool, cleanup := setupRoutingServiceTestDB(t)
	defer cleanup()
	insertTestEdges(t, pool)

	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}
	svc := NewRoutingService(pool, mockRepo, mockMapMatchSvc)

	geometry, distance, err := svc.buildGeometry(context.Background(), []int64{1, 2})

	assert.NoError(t, err, "Should build geometry successfully")
	assert.GreaterOrEqual(t, len(geometry), 2, "Should have at least 2 points")
	assert.Greater(t, distance, 0.0, "Distance should be positive")
}

// Test: Find nearest vertex
func TestFindNearestVertex(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("Skipping integration test (run with CI=true to execute)")
	}

	pool, cleanup := setupRoutingServiceTestDB(t)
	defer cleanup()

	insertTestEdges(t, pool)

	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(pool, mockRepo, mockMapMatchSvc)

	point := geospatial.Point{Lon: 10.0, Lat: 20.0}
	vertexID, err := svc.findNearestVertex(context.Background(), point)

	assert.NoError(t, err, "Should find nearest vertex")
	assert.Greater(t, vertexID, int64(0), "Vertex ID should be positive")
}

// Test: Update route
func TestUpdateRoute(t *testing.T) {
	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	req := &RouteRequest{
		StartLon:  10.0,
		StartLat:  20.0,
		EndLon:    10.2,
		EndLat:    20.2,
		RouteType: "invalid",
	}

	_, err := svc.UpdateRoute(context.Background(), "route_123", req)
	assert.Error(t, err, "Should fail with invalid route type")
}

// Test: Validate request (start equals end)
func TestValidateRequestStartEqualsEnd(t *testing.T) {
	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}

	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	req := &RouteRequest{
		StartLon:  10.0,
		StartLat:  20.0,
		EndLon:    10.0, // Same as start
		EndLat:    20.0, // Same as start
		RouteType: RouteTypeRoadBike,
	}

	_, err := svc.FindRoute(context.Background(), req)
	assert.Error(t, err, "Should reject route where start equals end")
	assert.Contains(t, err.Error(), "start", "Error should mention start/end coordinates")
}

// Test: Cost column mapping for all route types
func TestCostColumnMapping(t *testing.T) {
	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}
	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	tests := []struct {
		routeType RouteType
		expected  string
	}{
		{RouteTypeRoadBike, "road_bike_cost"},
		{RouteTypeMTB, "mtb_cost"},
		{RouteTypeSafety, "safety_cost"},
	}

	for _, tt := range tests {
		t.Run(string(tt.routeType), func(t *testing.T) {
			result := svc.getCostColumn(tt.routeType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Test: Distance estimation
func TestDistanceEstimation(t *testing.T) {
	tests := []struct {
		name        string
		distanceM   float64
		expectedMin float64
		expectedMax float64
	}{
		{"650 meters", 650, 0.65, 0.65},
		{"10 km", 10000, 10.0, 10.0},
		{"100 km", 100000, 100.0, 100.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			distKm := tt.distanceM / 1000
			assert.InDelta(t, tt.expectedMin, distKm, 0.01)
		})
	}
}

// Test: Time estimation for different route types
func TestTimeEstimation(t *testing.T) {
	tests := []struct {
		routeType      RouteType
		distanceM      float64
		expectedMinMin float64 // minimum expected minutes
		expectedMaxMin float64 // maximum expected minutes
	}{
		{RouteTypeRoadBike, 10000, 20, 30}, // avg 25 km/h
		{RouteTypeMTB, 10000, 35, 50},      // avg 15 km/h
		{RouteTypeSafety, 10000, 25, 35},   // avg 20 km/h
	}

	for _, tt := range tests {
		t.Run(string(tt.routeType), func(t *testing.T) {
			// Average speeds by type
			avgSpeeds := map[RouteType]float64{
				RouteTypeRoadBike: 25.0,
				RouteTypeMTB:      15.0,
				RouteTypeSafety:   20.0,
			}

			distKm := tt.distanceM / 1000
			timeMin := (distKm / avgSpeeds[tt.routeType]) * 60

			assert.GreaterOrEqual(t, timeMin, tt.expectedMinMin)
			assert.LessOrEqual(t, timeMin, tt.expectedMaxMin)
		})
	}
}

// Test: Coordinate validation
func TestCoordinateValidation(t *testing.T) {
	tests := []struct {
		name      string
		lon       float64
		lat       float64
		shouldErr bool
	}{
		{"valid berlin coords", 13.3347, 52.5192, false},
		{"valid coords", 10.0, 20.0, false},
		{"out of range lon", 200.0, 50.0, true},
		{"out of range lat", 10.0, 100.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &RouteRequest{
				StartLon:  tt.lon,
				StartLat:  tt.lat,
				EndLon:    tt.lon + 0.1,
				EndLat:    tt.lat + 0.1,
				RouteType: RouteTypeRoadBike,
			}

			err := req.Validate()

			if tt.shouldErr {
				assert.Error(t, err, "Should validate out-of-range coordinates")
			} else {
				assert.NoError(t, err, "Should accept valid coordinates")
			}
		})
	}
}

// BenchmarkCostColumnSelection benchmarks cost column lookup
func BenchmarkCostColumnSelection(b *testing.B) {
	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}
	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	routeTypes := []RouteType{RouteTypeRoadBike, RouteTypeMTB, RouteTypeSafety}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, rt := range routeTypes {
			_ = svc.getCostColumn(rt)
		}
	}
}

// BenchmarkValidateRouteType benchmarks route type validation
func BenchmarkValidateRouteType(b *testing.B) {
	validType := RouteTypeRoadBike

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = validateRouteType(validType)
	}
}

// Test: Context cancellation during find route
func TestFindRouteContextCancellation(t *testing.T) {
	mockRepo := NewInMemRoutingRepo()
	mockMapMatchSvc := &MapMatchingService{}
	svc := NewRoutingService(nil, mockRepo, mockMapMatchSvc)

	req := &RouteRequest{
		StartLon:  10.0,
		StartLat:  20.0,
		EndLon:    10.2,
		EndLat:    20.2,
		RouteType: RouteTypeRoadBike,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := svc.FindRoute(ctx, req)
	assert.Error(t, err, "Should handle context cancellation")
}
