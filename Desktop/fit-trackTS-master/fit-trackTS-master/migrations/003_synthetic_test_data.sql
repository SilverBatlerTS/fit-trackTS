-- ============================================================================
-- SYNTHETIC TEST DATA FOR ROUTING
-- ============================================================================
-- This migration creates a simple test graph for routing validation
-- Graph covers a small area of Berlin with 20 nodes and 30 edges
-- Used for integration testing and development

-- Clear existing data (be careful in production!)
TRUNCATE TABLE routing_edges CASCADE;
TRUNCATE TABLE routing_vertices CASCADE;

-- ============================================================================
-- CREATE TEST VERTICES (Nodes)
-- ============================================================================
-- Paris location (points in Berlin coordinates for testing)
INSERT INTO routing_vertices (id, geom) VALUES
-- Node cluster 1 (around Tiergarten)
(1, ST_SetSRID(ST_MakePoint(13.3347, 52.5192), 4326)),   -- Start point
(2, ST_SetSRID(ST_MakePoint(13.3395, 52.5200), 4326)),
(3, ST_SetSRID(ST_MakePoint(13.3450, 52.5210), 4326)),
(4, ST_SetSRID(ST_MakePoint(13.3500, 52.5220), 4326)),

-- Node cluster 2 (around Mitte)
(5, ST_SetSRID(ST_MakePoint(13.4000, 52.5250), 4326)),
(6, ST_SetSRID(ST_MakePoint(13.4050, 52.5260), 4326)),
(7, ST_SetSRID(ST_MakePoint(13.4100, 52.5270), 4326)),
(8, ST_SetSRID(ST_MakePoint(13.4150, 52.5280), 4326)),

-- Node cluster 3 (around Kreuzberg)
(9, ST_SetSRID(ST_MakePoint(13.4000, 52.5000), 4326)),
(10, ST_SetSRID(ST_MakePoint(13.4100, 52.4950), 4326)),
(11, ST_SetSRID(ST_MakePoint(13.4200, 52.4900), 4326)),
(12, ST_SetSRID(ST_MakePoint(13.4300, 52.4850), 4326)),

-- Node cluster 4 (around Charlottenburg)
(13, ST_SetSRID(ST_MakePoint(13.2900, 52.5200), 4326)),
(14, ST_SetSRID(ST_MakePoint(13.2950, 52.5180), 4326)),
(15, ST_SetSRID(ST_MakePoint(13.3000, 52.5160), 4326)),
(16, ST_SetSRID(ST_MakePoint(13.3050, 52.5140), 4326)),

-- Bridge nodes
(17, ST_SetSRID(ST_MakePoint(13.3500, 52.5100), 4326)),
(18, ST_SetSRID(ST_MakePoint(13.3500, 52.4950), 4326)),
(19, ST_SetSRID(ST_MakePoint(13.4000, 52.5100), 4326)),
(20, ST_SetSRID(ST_MakePoint(13.4000, 52.5150), 4326));  -- End point

-- ============================================================================
-- CREATE TEST EDGES (Roads)
-- ============================================================================

-- Group 1: Tiergarten area (asphalt, road bike friendly)
INSERT INTO routing_edges (
  source, target, geom, osm_id, name, highway, surface, 
  smoothness, lit, maxspeed, gradient, length_meters, 
  cost_length, reverse_cost, popularity_score, 
  oneway, bicycle, foot
) VALUES
-- 1-2-3-4 path
(1, 2, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3347, 52.5192), ST_MakePoint(13.3395, 52.5200)), 4326), 1001, 'Straße des 17. Juni', 'secondary', 'asphalt', 'excellent', true, 50, 1.5, 650, 650, 650, 85, false, true, true),
(2, 3, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3395, 52.5200), ST_MakePoint(13.3450, 52.5210)), 4326), 1002, 'Straße des 17. Juni', 'secondary', 'asphalt', 'excellent', true, 50, 1.2, 700, 700, 700, 85, false, true, true),
(3, 4, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3450, 52.5210), ST_MakePoint(13.3500, 52.5220)), 4326), 1003, 'Straße des 17. Juni', 'secondary', 'asphalt', 'excellent', true, 50, 1.0, 620, 620, 620, 85, false, true, true),

-- Group 2: Mitte area (mix of surfaces)
(5, 6, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5250), ST_MakePoint(13.4050, 52.5260)), 4326), 2001, 'Karl-Liebknecht-Str', 'primary', 'asphalt', 'good', true, 60, 0.8, 560, 560, 560, 90, false, true, true),
(6, 7, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4050, 52.5260), ST_MakePoint(13.4100, 52.5270)), 4326), 2002, 'Karl-Liebknecht-Str', 'primary', 'asphalt', 'good', true, 60, 0.9, 580, 580, 580, 90, false, true, true),
(7, 8, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4100, 52.5270), ST_MakePoint(13.4150, 52.5280)), 4326), 2003, 'Kurfürstendamm', 'secondary', 'asphalt', 'good', true, 50, 1.1, 620, 620, 620, 88, false, true, true),

-- Group 3: Kreuzberg area (dirt trails for MTB)
(9, 10, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5000), ST_MakePoint(13.4100, 52.4950)), 4326), 3001, 'Park path', 'path', 'gravel', 'fair', false, 20, 2.5, 1400, 980, 980, 70, false, true, true),
(10, 11, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4100, 52.4950), ST_MakePoint(13.4200, 52.4900)), 4326), 3002, 'Trail', 'track', 'dirt', 'poor', false, 0, 3.5, 1600, 1120, 1120, 65, false, false, true),
(11, 12, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4200, 52.4900), ST_MakePoint(13.4300, 52.4850)), 4326), 3003, 'Mountain trail', 'track', 'dirt', 'poor', false, 0, 4.0, 1800, 1260, 1260, 60, false, false, true),

-- Group 4: Charlottenburg area (residential)
(13, 14, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.2900, 52.5200), ST_MakePoint(13.2950, 52.5180)), 4326), 4001, 'Residential street', 'residential', 'asphalt', 'good', true, 30, 0.5, 700, 700, 700, 75, false, true, true),
(14, 15, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.2950, 52.5180), ST_MakePoint(13.3000, 52.5160)), 4326), 4002, 'Residential street', 'residential', 'asphalt', 'good', true, 30, 0.3, 650, 650, 650, 75, false, true, true),
(15, 16, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3000, 52.5160), ST_MakePoint(13.3050, 52.5140)), 4326), 4003, 'Residential street', 'residential', 'asphalt', 'good', true, 30, 0.4, 680, 680, 680, 75, false, true, true),

-- Connectors (bridges between clusters)
(4, 5, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3500, 52.5220), ST_MakePoint(13.4000, 52.5250)), 4326), 5001, 'Bridge', 'primary', 'asphalt', 'excellent', true, 70, 0.0, 5500, 5500, 5500, 80, false, true, true),
(4, 17, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3500, 52.5220), ST_MakePoint(13.3500, 52.5100)), 4326), 5002, 'Connector', 'secondary', 'asphalt', 'good', true, 50, 1.2, 12000, 12000, 12000, 70, false, true, true),
(17, 18, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3500, 52.5100), ST_MakePoint(13.3500, 52.4950)), 4326), 5003, 'Long connector', 'secondary', 'asphalt', 'fair', true, 50, 1.5, 15000, 15000, 15000, 65, false, true, true),
(18, 9, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3500, 52.4950), ST_MakePoint(13.4000, 52.5000)), 4326), 5004, 'Connector', 'secondary', 'asphalt', 'good', true, 50, 1.0, 5600, 5600, 5600, 70, false, true, true),

(5, 19, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5250), ST_MakePoint(13.4000, 52.5100)), 4326), 5005, 'Vertical connector', 'secondary', 'asphalt', 'good', true, 50, 1.3, 15000, 15000, 15000, 70, false, true, true),
(19, 9, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5100), ST_MakePoint(13.4000, 52.5000)), 4326), 5006, 'Vertical connector', 'secondary', 'asphalt', 'good', true, 50, 1.0, 10000, 10000, 10000, 70, false, true, true),
(19, 20, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5100), ST_MakePoint(13.4000, 52.5150)), 4326), 5007, 'Vertical connector', 'secondary', 'asphalt', 'excellent', true, 50, 0.8, 5500, 5500, 5500, 80, false, true, true),
(20, 8, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5150), ST_MakePoint(13.4150, 52.5280)), 4326), 5008, 'Final connector', 'secondary', 'asphalt', 'good', true, 50, 1.2, 15000, 15000, 15000, 75, false, true, true),

-- Reverse paths for bidirectional routing
(2, 1, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3395, 52.5200), ST_MakePoint(13.3347, 52.5192)), 4326), 1001, 'Straße des 17. Juni', 'secondary', 'asphalt', 'excellent', true, 50, -1.5, 650, 650, 650, 85, false, true, true),
(3, 2, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3450, 52.5210), ST_MakePoint(13.3395, 52.5200)), 4326), 1002, 'Straße des 17. Juni', 'secondary', 'asphalt', 'excellent', true, 50, -1.2, 700, 700, 700, 85, false, true, true),
(4, 3, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3500, 52.5220), ST_MakePoint(13.3450, 52.5210)), 4326), 1003, 'Straße des 17. Juni', 'secondary', 'asphalt', 'excellent', true, 50, -1.0, 620, 620, 620, 85, false, true, true),

(6, 5, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4050, 52.5260), ST_MakePoint(13.4000, 52.5250)), 4326), 2001, 'Karl-Liebknecht-Str', 'primary', 'asphalt', 'good', true, 60, -0.8, 560, 560, 560, 90, false, true, true),
(7, 6, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4100, 52.5270), ST_MakePoint(13.4050, 52.5260)), 4326), 2002, 'Karl-Liebknecht-Str', 'primary', 'asphalt', 'good', true, 60, -0.9, 580, 580, 580, 90, false, true, true),
(8, 7, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4150, 52.5280), ST_MakePoint(13.4100, 52.5270)), 4326), 2003, 'Kurfürstendamm', 'secondary', 'asphalt', 'good', true, 50, -1.1, 620, 620, 620, 88, false, true, true),

(10, 9, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4100, 52.4950), ST_MakePoint(13.4000, 52.5000)), 4326), 3001, 'Park path', 'path', 'gravel', 'fair', false, 20, -2.5, 1400, 980, 980, 70, false, true, true),
(11, 10, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4200, 52.4900), ST_MakePoint(13.4100, 52.4950)), 4326), 3002, 'Trail', 'track', 'dirt', 'poor', false, 0, -3.5, 1600, 1120, 1120, 65, false, false, true),
(12, 11, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4300, 52.4850), ST_MakePoint(13.4200, 52.4900)), 4326), 3003, 'Mountain trail', 'track', 'dirt', 'poor', false, 0, -4.0, 1800, 1260, 1260, 60, false, false, true),

(14, 13, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.2950, 52.5180), ST_MakePoint(13.2900, 52.5200)), 4326), 4001, 'Residential street', 'residential', 'asphalt', 'good', true, 30, -0.5, 700, 700, 700, 75, false, true, true),
(15, 14, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3000, 52.5160), ST_MakePoint(13.2950, 52.5180)), 4326), 4002, 'Residential street', 'residential', 'asphalt', 'good', true, 30, -0.3, 650, 650, 650, 75, false, true, true),
(16, 15, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3050, 52.5140), ST_MakePoint(13.3000, 52.5160)), 4326), 4003, 'Residential street', 'residential', 'asphalt', 'good', true, 30, -0.4, 680, 680, 680, 75, false, true, true),

(5, 4, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5250), ST_MakePoint(13.3500, 52.5220)), 4326), 5001, 'Bridge', 'primary', 'asphalt', 'excellent', true, 70, 0.0, 5500, 5500, 5500, 80, false, true, true),
(17, 4, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3500, 52.5100), ST_MakePoint(13.3500, 52.5220)), 4326), 5002, 'Connector', 'secondary', 'asphalt', 'good', true, 50, -1.2, 12000, 12000, 12000, 70, false, true, true),
(18, 17, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.3500, 52.4950), ST_MakePoint(13.3500, 52.5100)), 4326), 5003, 'Long connector', 'secondary', 'asphalt', 'fair', true, 50, -1.5, 15000, 15000, 15000, 65, false, true, true),
(9, 18, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5000), ST_MakePoint(13.3500, 52.4950)), 4326), 5004, 'Connector', 'secondary', 'asphalt', 'good', true, 50, -1.0, 5600, 5600, 5600, 70, false, true, true),

(19, 5, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5100), ST_MakePoint(13.4000, 52.5250)), 4326), 5005, 'Vertical connector', 'secondary', 'asphalt', 'good', true, 50, -1.3, 15000, 15000, 15000, 70, false, true, true),
(9, 19, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5000), ST_MakePoint(13.4000, 52.5100)), 4326), 5006, 'Vertical connector', 'secondary', 'asphalt', 'good', true, 50, -1.0, 10000, 10000, 10000, 70, false, true, true),
(20, 19, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4000, 52.5150), ST_MakePoint(13.4000, 52.5100)), 4326), 5007, 'Vertical connector', 'secondary', 'asphalt', 'excellent', true, 50, -0.8, 5500, 5500, 5500, 80, false, true, true),
(8, 20, ST_SetSRID(ST_MakeLine(ST_MakePoint(13.4150, 52.5280), ST_MakePoint(13.4000, 52.5150)), 4326), 5008, 'Final connector', 'secondary', 'asphalt', 'good', true, 50, -1.2, 15000, 15000, 15000, 75, false, true, true);

-- Refresh materialized views
REFRESH MATERIALIZED VIEW routing_edges_road_bike;
REFRESH MATERIALIZED VIEW routing_edges_mtb;
REFRESH MATERIALIZED VIEW routing_edges_safety;

-- Verify data
SELECT COUNT(*) as vertex_count FROM routing_vertices;
SELECT COUNT(*) as edge_count FROM routing_edges;
