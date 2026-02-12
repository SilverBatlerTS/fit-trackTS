-- ============================================================================
-- PGROUTING SETUP
-- ============================================================================
-- This migration sets up pgRouting functions and prepares the graph
-- Run this AFTER scripts/build_routing_from_osm2pgsql.sql has populated routing_edges and routing_vertices

-- Ensure PostGIS/pgRouting extensions exist and are up to date
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pgrouting;
DO $$
BEGIN
    ALTER EXTENSION pgrouting UPDATE;
EXCEPTION
    WHEN OTHERS THEN
        RAISE NOTICE 'Could not update pgrouting extension, it may already be at latest version';
END $$;

-- Analyze for better query planning
ANALYZE routing_edges;
ANALYZE routing_vertices;

-- ============================================================================
-- ROUTING COST FUNCTIONS
-- ============================================================================

-- Function: Calculate cost for Road Bike routing
CREATE OR REPLACE FUNCTION road_bike_cost(
    length_meters DOUBLE PRECISION,
    surface TEXT,
    maxspeed DOUBLE PRECISION,
    gradient DOUBLE PRECISION
) RETURNS DOUBLE PRECISION AS $$
DECLARE
    surface_eff TEXT;
    maxspeed_eff DOUBLE PRECISION;
    gradient_eff DOUBLE PRECISION;
    speed_ms DOUBLE PRECISION;
    base_time DOUBLE PRECISION;
    surface_penalty DOUBLE PRECISION;
    gradient_penalty DOUBLE PRECISION;
BEGIN
    surface_eff := COALESCE(surface, 'asphalt');
    maxspeed_eff := COALESCE(maxspeed, 30);
    gradient_eff := COALESCE(gradient, 0);

    -- Base time in seconds (length / speed)
    -- Convert maxspeed from km/h to m/s
    speed_ms := GREATEST(maxspeed_eff * 1000.0 / 3600.0, 1.0);
    base_time := length_meters / speed_ms;
    
    -- Surface penalty multiplier
    surface_penalty := CASE 
        WHEN surface_eff = 'asphalt' THEN 1.0
        WHEN surface_eff = 'concrete' THEN 1.0
        WHEN surface_eff = 'paved' THEN 1.1
        WHEN surface_eff = 'gravel' THEN 1.6
        WHEN surface_eff = 'dirt' THEN 2.2
        WHEN surface_eff = 'cobblestone' THEN 2.5
        ELSE 2.0  -- Unknown surfaces are penalized
    END;
    
    -- Avoid steep gradients (simplified)
    gradient_penalty := CASE
        WHEN ABS(gradient_eff) > 10 THEN 3.0
        WHEN ABS(gradient_eff) > 6 THEN 2.0
        WHEN ABS(gradient_eff) > 3 THEN 1.5
        ELSE 1.0
    END;
    
    RETURN base_time * surface_penalty * gradient_penalty;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function: Calculate cost for MTB routing
CREATE OR REPLACE FUNCTION mtb_cost(
    length_meters DOUBLE PRECISION,
    surface TEXT,
    maxspeed DOUBLE PRECISION,
    gradient DOUBLE PRECISION
) RETURNS DOUBLE PRECISION AS $$
DECLARE
    surface_eff TEXT;
    maxspeed_eff DOUBLE PRECISION;
    gradient_eff DOUBLE PRECISION;
    speed_ms DOUBLE PRECISION;
    base_time DOUBLE PRECISION;
    surface_penalty DOUBLE PRECISION;
    gradient_penalty DOUBLE PRECISION;
BEGIN
    surface_eff := COALESCE(surface, 'asphalt');
    maxspeed_eff := COALESCE(maxspeed, 20);
    gradient_eff := COALESCE(gradient, 0);

    -- MTB prefers unpaved surfaces but still considers speed
    speed_ms := GREATEST(maxspeed_eff * 1000.0 / 3600.0, 1.0);
    base_time := length_meters / speed_ms;
    
    -- Surface preference for MTB (inverse of road bike)
    surface_penalty := CASE 
        WHEN surface_eff = 'dirt' THEN 0.8
        WHEN surface_eff = 'gravel' THEN 0.9
        WHEN surface_eff = 'asphalt' THEN 1.2
        WHEN surface_eff = 'paved' THEN 1.2
        WHEN surface_eff = 'cobblestone' THEN 2.0
        ELSE 1.5
    END;
    
    -- MTB handles gradients better than road bikes
    gradient_penalty := CASE
        WHEN ABS(gradient_eff) > 15 THEN 2.0
        WHEN ABS(gradient_eff) > 10 THEN 1.5
        WHEN ABS(gradient_eff) > 5 THEN 1.2
        ELSE 1.0
    END;
    
    RETURN base_time * surface_penalty * gradient_penalty;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function: Calculate cost for Safety routing
CREATE OR REPLACE FUNCTION safety_cost(
    length_meters DOUBLE PRECISION,
    surface TEXT,
    maxspeed DOUBLE PRECISION,
    gradient DOUBLE PRECISION
) RETURNS DOUBLE PRECISION AS $$
DECLARE
    surface_eff TEXT;
    maxspeed_eff DOUBLE PRECISION;
    gradient_eff DOUBLE PRECISION;
    speed_ms DOUBLE PRECISION;
    base_time DOUBLE PRECISION;
    surface_penalty DOUBLE PRECISION;
    gradient_penalty DOUBLE PRECISION;
BEGIN
    surface_eff := COALESCE(surface, 'asphalt');
    maxspeed_eff := COALESCE(maxspeed, 25);
    gradient_eff := COALESCE(gradient, 0);

    -- Safety routing prioritizes bike paths and low-traffic roads
    speed_ms := GREATEST(maxspeed_eff * 1000.0 / 3600.0, 1.0);
    base_time := length_meters / speed_ms;
    
    -- Surface penalty (prefer well-maintained surfaces)
    surface_penalty := CASE 
        WHEN surface_eff = 'asphalt' THEN 1.0
        WHEN surface_eff = 'concrete' THEN 1.0
        WHEN surface_eff = 'paved' THEN 1.1
        WHEN surface_eff = 'gravel' THEN 1.4
        WHEN surface_eff = 'dirt' THEN 1.8
        WHEN surface_eff = 'cobblestone' THEN 2.2
        ELSE 1.6
    END;
    
    -- Safety prefers gentle gradients
    gradient_penalty := CASE
        WHEN ABS(gradient_eff) > 8 THEN 2.5
        WHEN ABS(gradient_eff) > 5 THEN 1.8
        WHEN ABS(gradient_eff) > 3 THEN 1.3
        ELSE 1.0
    END;
    
    RETURN base_time * surface_penalty * gradient_penalty;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- ============================================================================
-- MATERIALIZED VIEWS FOR ROUTING (Performance optimization)
-- ============================================================================

-- Pre-computed costs for road bike routing
DROP MATERIALIZED VIEW IF EXISTS routing_edges_road_bike;
CREATE MATERIALIZED VIEW routing_edges_road_bike AS
SELECT
    id,
    source,
    target,
    geom,
    CASE
        WHEN oneway = '-1' THEN 1e12
        ELSE road_bike_cost(length_meters, surface, maxspeed, gradient)
    END AS cost,
    CASE
        WHEN oneway = 'yes' THEN 1e12
        ELSE road_bike_cost(length_meters, surface, maxspeed, gradient)
    END AS reverse_cost
FROM routing_edges
WHERE source IS NOT NULL AND target IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_routing_edges_road_bike_id ON routing_edges_road_bike(id);
CREATE INDEX idx_routing_edges_road_bike_geom ON routing_edges_road_bike USING GIST(geom);
CREATE INDEX idx_routing_edges_road_bike_source ON routing_edges_road_bike(source);
CREATE INDEX idx_routing_edges_road_bike_target ON routing_edges_road_bike(target);

-- Pre-computed costs for MTB routing
DROP MATERIALIZED VIEW IF EXISTS routing_edges_mtb;
CREATE MATERIALIZED VIEW routing_edges_mtb AS
SELECT
    id,
    source,
    target,
    geom,
    CASE
        WHEN oneway = '-1' THEN 1e12
        ELSE mtb_cost(length_meters, surface, maxspeed, gradient)
    END AS cost,
    CASE
        WHEN oneway = 'yes' THEN 1e12
        ELSE mtb_cost(length_meters, surface, maxspeed, gradient)
    END AS reverse_cost
FROM routing_edges
WHERE source IS NOT NULL AND target IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_routing_edges_mtb_id ON routing_edges_mtb(id);
CREATE INDEX idx_routing_edges_mtb_geom ON routing_edges_mtb USING GIST(geom);
CREATE INDEX idx_routing_edges_mtb_source ON routing_edges_mtb(source);
CREATE INDEX idx_routing_edges_mtb_target ON routing_edges_mtb(target);

-- Pre-computed costs for safety routing
DROP MATERIALIZED VIEW IF EXISTS routing_edges_safety;
CREATE MATERIALIZED VIEW routing_edges_safety AS
SELECT
    id,
    source,
    target,
    geom,
    CASE
        WHEN oneway = '-1' THEN 1e12
        ELSE safety_cost(length_meters, surface, maxspeed, gradient)
    END AS cost,
    CASE
        WHEN oneway = 'yes' THEN 1e12
        ELSE safety_cost(length_meters, surface, maxspeed, gradient)
    END AS reverse_cost
FROM routing_edges
WHERE source IS NOT NULL AND target IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_routing_edges_safety_id ON routing_edges_safety(id);
CREATE INDEX idx_routing_edges_safety_geom ON routing_edges_safety USING GIST(geom);
CREATE INDEX idx_routing_edges_safety_source ON routing_edges_safety(source);
CREATE INDEX idx_routing_edges_safety_target ON routing_edges_safety(target);

-- Refresh function for materialized views (call after updating routing_edges)
CREATE OR REPLACE FUNCTION refresh_routing_views()
RETURNS VOID AS $$
BEGIN
    REFRESH MATERIALIZED VIEW routing_edges_road_bike;
    REFRESH MATERIALIZED VIEW routing_edges_mtb;
    REFRESH MATERIALIZED VIEW routing_edges_safety;
END;
$$ LANGUAGE plpgsql;
