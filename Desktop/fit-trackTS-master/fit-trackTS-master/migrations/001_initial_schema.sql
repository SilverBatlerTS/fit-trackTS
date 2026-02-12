-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pgrouting; -- pgRouting requires custom image or manual install
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================================
-- USERS TABLE
-- ============================================================================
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

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);

-- ============================================================================
-- ACTIVITIES TABLE (for Dashboard)
-- ============================================================================
CREATE TABLE activities (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- Activity metadata
    name VARCHAR(255),
    sport_type VARCHAR(50) NOT NULL, -- 'road_bike', 'mtb', 'running', 'hiking', etc.
    activity_date TIMESTAMP WITH TIME ZONE NOT NULL,
    
    -- Geometry (PostGIS LineString)
    geometry GEOMETRY(LINESTRING, 4326) NOT NULL,
    
    -- Metrics
    distance_meters DECIMAL(10, 2) NOT NULL, -- Total distance in meters
    elevation_gain_meters DECIMAL(8, 2) DEFAULT 0, -- Total elevation gain
    elevation_loss_meters DECIMAL(8, 2) DEFAULT 0, -- Total elevation loss
    duration_seconds INTEGER NOT NULL, -- Total time in seconds
    avg_heart_rate INTEGER, -- Average heart rate (bpm)
    max_heart_rate INTEGER, -- Maximum heart rate (bpm)
    avg_watts INTEGER, -- Average power (watts)
    max_watts INTEGER, -- Maximum power (watts)
    avg_speed_kmh DECIMAL(5, 2), -- Average speed (km/h)
    max_speed_kmh DECIMAL(5, 2), -- Maximum speed (km/h)
    
    -- File info
    file_type VARCHAR(10) NOT NULL, -- 'fit', 'gpx', 'tcx'
    file_path TEXT, -- Path to uploaded file
    
    -- Processing status
    processing_status VARCHAR(20) DEFAULT 'pending', -- 'pending', 'processing', 'completed', 'failed'
    error_message TEXT,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- PostGIS spatial index for geometry queries
CREATE INDEX idx_activities_geometry ON activities USING GIST(geometry);
CREATE INDEX idx_activities_user_id ON activities(user_id);
CREATE INDEX idx_activities_sport_type ON activities(sport_type);
CREATE INDEX idx_activities_activity_date ON activities(activity_date DESC);
CREATE INDEX idx_activities_user_date ON activities(user_id, activity_date DESC);

-- ============================================================================
-- ROUTING_EDGES TABLE (for pgRouting with OSM data)
-- ============================================================================
-- This table is populated by scripts/build_routing_from_osm2pgsql.sql
-- Contains OSM road network with required tags for multi-criteria routing
CREATE TABLE routing_edges (
    id BIGSERIAL PRIMARY KEY,
    source BIGINT,
    target BIGINT,
    
    -- Geometry (PostGIS LineString)
    geom GEOMETRY(LINESTRING, 4326) NOT NULL,
    
    -- OSM tags (required for cost functions)
    osm_id BIGINT,
    name VARCHAR(255),
    highway VARCHAR(50), -- 'primary', 'secondary', 'tertiary', 'residential', 'path', 'track', etc.
    surface VARCHAR(50), -- 'asphalt', 'concrete', 'dirt', 'gravel', 'paved', 'unpaved', etc.
    smoothness VARCHAR(50), -- 'excellent', 'good', 'intermediate', 'bad', 'very_bad', etc.
    lit BOOLEAN, -- Street lighting
    maxspeed INTEGER, -- Maximum speed (km/h)
    gradient DECIMAL(5, 2), -- Average gradient percentage (positive = uphill)
    
    -- Routing attributes
    length_meters DECIMAL(10, 2) NOT NULL, -- Edge length in meters
    cost_length DECIMAL(10, 2) NOT NULL, -- Base cost (default: length)
    reverse_cost DECIMAL(10, 2), -- Reverse cost (for one-way streets)
    
    -- Popularity score (incremented by map matching)
    popularity_score INTEGER DEFAULT 0,
    
    -- Additional OSM metadata
    oneway VARCHAR(10), -- 'yes', 'no', '-1' (reverse)
    bicycle VARCHAR(20), -- 'yes', 'no', 'designated', 'dismount', etc.
    foot VARCHAR(20), -- 'yes', 'no', 'designated', etc.
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Spatial index for geometry queries (CRITICAL for performance)
CREATE INDEX idx_routing_edges_geom ON routing_edges USING GIST(geom);
CREATE INDEX idx_routing_edges_source ON routing_edges(source);
CREATE INDEX idx_routing_edges_target ON routing_edges(target);
CREATE INDEX idx_routing_edges_highway ON routing_edges(highway);
CREATE INDEX idx_routing_edges_surface ON routing_edges(surface);
CREATE INDEX idx_routing_edges_popularity ON routing_edges(popularity_score DESC);

-- ============================================================================
-- ROUTING_VERTICES TABLE (for pgRouting)
-- ============================================================================
-- This table is populated by scripts/build_routing_from_osm2pgsql.sql
CREATE TABLE routing_vertices (
    id BIGSERIAL PRIMARY KEY,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    cnt INTEGER, -- Number of edges connected
    chk INTEGER, -- Check flag for routing
    ein INTEGER, -- Edge in count
    eout INTEGER -- Edge out count
);

CREATE INDEX idx_routing_vertices_geom ON routing_vertices USING GIST(geom);

-- ============================================================================
-- REFRESH TOKENS TABLE (for JWT refresh token rotation)
-- ============================================================================
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL, -- Hashed refresh token
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

-- ============================================================================
-- FUNCTIONS & TRIGGERS
-- ============================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for users table
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Trigger for activities table
CREATE TRIGGER update_activities_updated_at
    BEFORE UPDATE ON activities
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Function to increment popularity_score on routing_edges
-- Called during map matching when activity geometry snaps to an edge
CREATE OR REPLACE FUNCTION increment_edge_popularity(edge_id BIGINT)
RETURNS VOID AS $$
BEGIN
    UPDATE routing_edges
    SET popularity_score = popularity_score + 1
    WHERE id = edge_id;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- VIEWS (for Dashboard queries)
-- ============================================================================

-- View for activity summary (used in Dashboard table)
CREATE OR REPLACE VIEW activity_summary AS
SELECT
    a.id,
    a.user_id,
    a.name,
    a.sport_type,
    a.activity_date,
    a.distance_meters / 1000.0 AS distance_km,
    a.elevation_gain_meters AS elevation_m,
    a.duration_seconds,
    a.avg_heart_rate,
    a.avg_watts,
    a.avg_speed_kmh,
    a.processing_status,
    u.username,
    u.first_name,
    u.last_name
FROM activities a
JOIN users u ON a.user_id = u.id;
