-- ============================================================================
-- PGROUTING SETUP
-- ============================================================================
-- This migration sets up pgRouting functions and prepares the graph
-- Run this AFTER osm2pgrouting has populated routing_edges and routing_vertices

-- Analyze tables for query planner
ANALYZE routing_edges;
ANALYZE routing_vertices;

-- Create topology (if not already created by osm2pgrouting)
-- This function creates the network topology from edges and vertices
SELECT pgr_createTopology('routing_edges', 0.00001, 'geom', 'id', 'source', 'target');

-- ============================================================================
-- ROUTING COST FUNCTIONS
-- ============================================================================

-- Function: Calculate cost for Road Bike routing
-- Penalizes non-asphalt surfaces
CREATE OR REPLACE FUNCTION road_bike_cost(
    length_meters DECIMAL,
    surface VARCHAR,
    maxspeed INTEGER,
    gradient DECIMAL
) RETURNS DECIMAL AS $$
DECLARE
    cost DECIMAL;
    surface_penalty DECIMAL := 1.0;
BEGIN
    cost := length_meters;
    
    -- Penalize non-asphalt surfaces
    IF surface IS NULL OR surface NOT IN ('asphalt', 'concrete', 'paved') THEN
        surface_penalty := 2.0; -- Double the cost for unpaved surfaces
    END IF;
    
    -- Penalize high-speed roads (safety)
    IF maxspeed IS NOT NULL AND maxspeed > 60 THEN
        surface_penalty := surface_penalty * 1.5;
    END IF;
    
    -- Slight penalty for steep gradients (optional, can be adjusted)
    IF gradient IS NOT NULL AND gradient > 10 THEN
        surface_penalty := surface_penalty * 1.2;
    END IF;
    
    RETURN cost * surface_penalty;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function: Calculate cost for MTB routing
-- Bonuses for dirt surfaces and steep gradients
CREATE OR REPLACE FUNCTION mtb_cost(
    length_meters DECIMAL,
    surface VARCHAR,
    gradient DECIMAL,
    highway VARCHAR
) RETURNS DECIMAL AS $$
DECLARE
    cost DECIMAL;
    surface_bonus DECIMAL := 1.0;
BEGIN
    cost := length_meters;
    
    -- Bonus for dirt/gravel surfaces (MTB preferred)
    IF surface IN ('dirt', 'gravel', 'unpaved', 'ground') THEN
        surface_bonus := 0.7; -- 30% cost reduction
    ELSIF surface IN ('asphalt', 'concrete', 'paved') THEN
        surface_bonus := 1.2; -- 20% cost increase (prefer trails)
    END IF;
    
    -- Bonus for steep gradients (MTB challenge)
    IF gradient IS NOT NULL AND gradient > 5 THEN
        surface_bonus := surface_bonus * 0.9; -- 10% additional bonus
    END IF;
    
    -- Prefer paths and tracks over roads
    IF highway IN ('path', 'track', 'bridleway') THEN
        surface_bonus := surface_bonus * 0.8;
    ELSIF highway IN ('primary', 'secondary', 'tertiary') THEN
        surface_bonus := surface_bonus * 1.3;
    END IF;
    
    RETURN cost * surface_bonus;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function: Calculate cost for Safety-focused routing
-- Avoids high-speed roads
CREATE OR REPLACE FUNCTION safety_cost(
    length_meters DECIMAL,
    maxspeed INTEGER,
    highway VARCHAR,
    lit BOOLEAN
) RETURNS DECIMAL AS $$
DECLARE
    cost DECIMAL;
    safety_factor DECIMAL := 1.0;
BEGIN
    cost := length_meters;
    
    -- Heavy penalty for high-speed roads
    IF maxspeed IS NOT NULL AND maxspeed > 60 THEN
        safety_factor := 5.0; -- 5x cost (strongly avoid)
    ELSIF maxspeed IS NOT NULL AND maxspeed > 50 THEN
        safety_factor := 2.0; -- 2x cost
    END IF;
    
    -- Prefer lit roads
    IF lit = TRUE THEN
        safety_factor := safety_factor * 0.9;
    END IF;
    
    -- Prefer residential/cycle paths
    IF highway IN ('residential', 'cycleway', 'path') THEN
        safety_factor := safety_factor * 0.8;
    ELSIF highway IN ('primary', 'trunk', 'motorway') THEN
        safety_factor := safety_factor * 2.0;
    END IF;
    
    RETURN cost * safety_factor;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- ============================================================================
-- MATERIALIZED VIEWS FOR ROUTING (Performance optimization)
-- ============================================================================

-- Pre-computed costs for road bike routing
CREATE MATERIALIZED VIEW IF NOT EXISTS routing_edges_road_bike AS
SELECT
    id,
    source,
    target,
    geom,
    road_bike_cost(length_meters, surface, maxspeed, gradient) AS cost,
    road_bike_cost(length_meters, surface, maxspeed, gradient) AS reverse_cost
FROM routing_edges
WHERE source IS NOT NULL AND target IS NOT NULL;

CREATE INDEX idx_routing_edges_road_bike_geom ON routing_edges_road_bike USING GIST(geom);
CREATE INDEX idx_routing_edges_road_bike_source ON routing_edges_road_bike(source);
CREATE INDEX idx_routing_edges_road_bike_target ON routing_edges_road_bike(target);

-- Pre-computed costs for MTB routing
CREATE MATERIALIZED VIEW IF NOT EXISTS routing_edges_mtb AS
SELECT
    id,
    source,
    target,
    geom,
    mtb_cost(length_meters, surface, gradient, highway) AS cost,
    mtb_cost(length_meters, surface, gradient, highway) AS reverse_cost
FROM routing_edges
WHERE source IS NOT NULL AND target IS NOT NULL;

CREATE INDEX idx_routing_edges_mtb_geom ON routing_edges_mtb USING GIST(geom);
CREATE INDEX idx_routing_edges_mtb_source ON routing_edges_mtb(source);
CREATE INDEX idx_routing_edges_mtb_target ON routing_edges_mtb(target);

-- Pre-computed costs for safety routing
CREATE MATERIALIZED VIEW IF NOT EXISTS routing_edges_safety AS
SELECT
    id,
    source,
    target,
    geom,
    safety_cost(length_meters, maxspeed, highway, lit) AS cost,
    safety_cost(length_meters, maxspeed, highway, lit) AS reverse_cost
FROM routing_edges
WHERE source IS NOT NULL AND target IS NOT NULL;

CREATE INDEX idx_routing_edges_safety_geom ON routing_edges_safety USING GIST(geom);
CREATE INDEX idx_routing_edges_safety_source ON routing_edges_safety(source);
CREATE INDEX idx_routing_edges_safety_target ON routing_edges_safety(target);

-- Refresh function for materialized views (call after updating routing_edges)
CREATE OR REPLACE FUNCTION refresh_routing_views()
RETURNS VOID AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY routing_edges_road_bike;
    REFRESH MATERIALIZED VIEW CONCURRENTLY routing_edges_mtb;
    REFRESH MATERIALIZED VIEW CONCURRENTLY routing_edges_safety;
END;
$$ LANGUAGE plpgsql;
