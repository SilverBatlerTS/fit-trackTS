package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// setupRoutingTestDB creates a test PostgreSQL container with PostGIS
func setupRoutingTestDB(t *testing.T) (string, func()) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	req := testcontainers.ContainerRequest{
		Image:        "pgrouting/pgrouting:16-3.5-4.0",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "fittrack_test",
		},
		WaitingFor: wait.ForAll(
			wait.ForListeningPort("5432/tcp"),
			wait.ForLog("database system is ready to accept connections"),
		).WithDeadline(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)

	host, err := container.Host(ctx)
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "5432")
	require.NoError(t, err)

	dsn := fmt.Sprintf("postgres://test:test@%s:%s/fittrack_test", host, port.Port())

	cleanup := func() {
		container.Terminate(context.Background())
	}

	return dsn, cleanup
}

// TestGetEdgeByID tests retrieving a single edge
func TestGetEdgeByID(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	dsn, cleanup := setupRoutingTestDB(t)
	defer cleanup()

	dbPool, err := pgxpool.New(context.Background(), dsn)
	require.NoError(t, err)
	defer dbPool.Close()

	// Create test schema with routing tables
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	createSchema := `
	CREATE EXTENSION IF NOT EXISTS postgis;
	CREATE EXTENSION IF NOT EXISTS pgrouting;
	
	CREATE TABLE routing_edges (
		id BIGSERIAL PRIMARY KEY,
		source BIGINT,
		target BIGINT,
		geom GEOMETRY(LINESTRING, 4326) NOT NULL,
		osm_id BIGINT,
		name VARCHAR(255),
		highway VARCHAR(50),
		surface VARCHAR(50),
		smoothness VARCHAR(50),
		lit BOOLEAN,
		maxspeed INTEGER,
		gradient DECIMAL(5, 2),
		length_meters DECIMAL(10, 2) NOT NULL,
		cost_length DECIMAL(10, 2) NOT NULL,
		reverse_cost DECIMAL(10, 2),
		popularity_score INTEGER DEFAULT 0,
		oneway VARCHAR(10),
		bicycle VARCHAR(20),
		foot VARCHAR(20),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE INDEX idx_routing_edges_geom ON routing_edges USING GIST(geom);
	`

	_, err = dbPool.Exec(ctx, createSchema)
	require.NoError(t, err)

	// Insert test edge
	insertEdge := `
	INSERT INTO routing_edges 
	(source, target, geom, name, highway, surface, length_meters, cost_length, popularity_score)
	VALUES
	(1, 2, ST_GeomFromText('LINESTRING(0 0, 1 1)', 4326), 'Main Street', 'residential', 'asphalt', 111320, 111320, 0)
	RETURNING id
	`

	var edgeID int64
	err = dbPool.QueryRow(ctx, insertEdge).Scan(&edgeID)
	require.NoError(t, err)

	// Test GetEdgeByID
	repo := NewRoutingRepository(dbPool)
	edge, err := repo.GetEdgeByID(edgeID)

	assert.NoError(t, err)
	assert.NotNil(t, edge)
	assert.Equal(t, edge.ID, edgeID)
	assert.Equal(t, *edge.Name, "Main Street")
	assert.Equal(t, *edge.Highway, "residential")
	assert.Equal(t, edge.LengthMeters, 111320.0)
}

// TestGetEdgesNear tests retrieving edges near a point
func TestGetEdgesNear(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	dsn, cleanup := setupRoutingTestDB(t)
	defer cleanup()

	dbPool, err := pgxpool.New(context.Background(), dsn)
	require.NoError(t, err)
	defer dbPool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create schema
	createSchema := `
	CREATE EXTENSION IF NOT EXISTS postgis;
	
	CREATE TABLE routing_edges (
		id BIGSERIAL PRIMARY KEY,
		source BIGINT,
		target BIGINT,
		geom GEOMETRY(LINESTRING, 4326) NOT NULL,
		osm_id BIGINT,
		name VARCHAR(255),
		highway VARCHAR(50),
		surface VARCHAR(50),
		smoothness VARCHAR(50),
		lit BOOLEAN,
		maxspeed INTEGER,
		gradient DECIMAL(5, 2),
		length_meters DECIMAL(10, 2) NOT NULL,
		cost_length DECIMAL(10, 2) NOT NULL,
		reverse_cost DECIMAL(10, 2),
		popularity_score INTEGER DEFAULT 0,
		oneway VARCHAR(10),
		bicycle VARCHAR(20),
		foot VARCHAR(20),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE INDEX idx_routing_edges_geom ON routing_edges USING GIST(geom);
	`

	_, err = dbPool.Exec(ctx, createSchema)
	require.NoError(t, err)

	// Insert test edges
	insertEdges := `
	INSERT INTO routing_edges 
	(source, target, geom, name, length_meters, cost_length)
	VALUES
	(1, 2, ST_GeomFromText('LINESTRING(0 0, 1 1)', 4326), 'Road 1', 111320, 111320),
	(2, 3, ST_GeomFromText('LINESTRING(0.5 0.5, 1.5 1.5)', 4326), 'Road 2', 111320, 111320),
	(3, 4, ST_GeomFromText('LINESTRING(50 50, 51 51)', 4326), 'Road 3', 111320, 111320)
	`

	_, err = dbPool.Exec(ctx, insertEdges)
	require.NoError(t, err)

	// Test GetEdgesNear
	repo := NewRoutingRepository(dbPool)
	edges, err := repo.GetEdgesNear(0, 0, 200000) // 200km radius

	assert.NoError(t, err)
	assert.Greater(t, len(edges), 0)
	// Should find roads 1 and 2, but not road 3 (which is far away)
	assert.LessOrEqual(t, len(edges), 2)
}

// TestIncrementPopularityScore tests incrementing edge popularity
func TestIncrementPopularityScore(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	dsn, cleanup := setupRoutingTestDB(t)
	defer cleanup()

	dbPool, err := pgxpool.New(context.Background(), dsn)
	require.NoError(t, err)
	defer dbPool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create schema
	createSchema := `
	CREATE EXTENSION IF NOT EXISTS postgis;
	
	CREATE TABLE routing_edges (
		id BIGSERIAL PRIMARY KEY,
		source BIGINT,
		target BIGINT,
		geom GEOMETRY(LINESTRING, 4326) NOT NULL,
		osm_id BIGINT,
		name VARCHAR(255),
		highway VARCHAR(50),
		surface VARCHAR(50),
		smoothness VARCHAR(50),
		lit BOOLEAN,
		maxspeed INTEGER,
		gradient DECIMAL(5, 2),
		length_meters DECIMAL(10, 2) NOT NULL,
		cost_length DECIMAL(10, 2) NOT NULL,
		reverse_cost DECIMAL(10, 2),
		popularity_score INTEGER DEFAULT 0,
		oneway VARCHAR(10),
		bicycle VARCHAR(20),
		foot VARCHAR(20),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = dbPool.Exec(ctx, createSchema)
	require.NoError(t, err)

	// Insert test edge
	insertEdge := `
	INSERT INTO routing_edges 
	(source, target, geom, name, length_meters, cost_length)
	VALUES
	(1, 2, ST_GeomFromText('LINESTRING(0 0, 1 1)', 4326), 'Test Road', 111320, 111320)
	RETURNING id
	`

	var edgeID int64
	err = dbPool.QueryRow(ctx, insertEdge).Scan(&edgeID)
	require.NoError(t, err)

	// Test IncrementPopularityScore
	repo := NewRoutingRepository(dbPool)

	// Initial increment
	err = repo.IncrementPopularityScore(edgeID)
	assert.NoError(t, err)

	// Verify increment
	edge, err := repo.GetEdgeByID(edgeID)
	assert.NoError(t, err)
	assert.Equal(t, edge.PopularityScore, 1)

	// Second increment
	err = repo.IncrementPopularityScore(edgeID)
	assert.NoError(t, err)

	edge, err = repo.GetEdgeByID(edgeID)
	assert.NoError(t, err)
	assert.Equal(t, edge.PopularityScore, 2)
}

// TestIncrementPopularityScoreBatch tests batch incrementing
func TestIncrementPopularityScoreBatch(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	dsn, cleanup := setupRoutingTestDB(t)
	defer cleanup()

	dbPool, err := pgxpool.New(context.Background(), dsn)
	require.NoError(t, err)
	defer dbPool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create schema
	createSchema := `
	CREATE EXTENSION IF NOT EXISTS postgis;
	
	CREATE TABLE routing_edges (
		id BIGSERIAL PRIMARY KEY,
		source BIGINT,
		target BIGINT,
		geom GEOMETRY(LINESTRING, 4326) NOT NULL,
		osm_id BIGINT,
		name VARCHAR(255),
		highway VARCHAR(50),
		surface VARCHAR(50),
		smoothness VARCHAR(50),
		lit BOOLEAN,
		maxspeed INTEGER,
		gradient DECIMAL(5, 2),
		length_meters DECIMAL(10, 2) NOT NULL,
		cost_length DECIMAL(10, 2) NOT NULL,
		reverse_cost DECIMAL(10, 2),
		popularity_score INTEGER DEFAULT 0,
		oneway VARCHAR(10),
		bicycle VARCHAR(20),
		foot VARCHAR(20),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = dbPool.Exec(ctx, createSchema)
	require.NoError(t, err)

	// Insert multiple test edges
	insertEdges := `
	INSERT INTO routing_edges 
	(source, target, geom, name, length_meters, cost_length)
	VALUES
	(1, 2, ST_GeomFromText('LINESTRING(0 0, 1 1)', 4326), 'Road 1', 111320, 111320),
	(2, 3, ST_GeomFromText('LINESTRING(1 1, 2 2)', 4326), 'Road 2', 111320, 111320),
	(3, 4, ST_GeomFromText('LINESTRING(2 2, 3 3)', 4326), 'Road 3', 111320, 111320)
	`

	_, err = dbPool.Exec(ctx, insertEdges)
	require.NoError(t, err)

	// Get edge IDs
	var edgeIDs []int64
	rows, err := dbPool.Query(ctx, "SELECT id FROM routing_edges ORDER BY id")
	require.NoError(t, err)
	defer rows.Close()

	for rows.Next() {
		var id int64
		err := rows.Scan(&id)
		require.NoError(t, err)
		edgeIDs = append(edgeIDs, id)
	}

	// Test batch increment
	repo := NewRoutingRepository(dbPool)
	err = repo.IncrementPopularityScoreBatch(edgeIDs)
	assert.NoError(t, err)

	// Verify all incremented
	for _, id := range edgeIDs {
		edge, err := repo.GetEdgeByID(id)
		assert.NoError(t, err)
		assert.Equal(t, edge.PopularityScore, 1)
	}
}
