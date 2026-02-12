INSERT INTO routing_vertices (geom, cnt, chk, ein, eout) VALUES
(ST_Point(13.30, 52.54), 1, 1, 0, 1),
(ST_Point(13.35, 52.54), 2, 1, 1, 1),
(ST_Point(13.40, 52.52), 1, 1, 0, 1),
(ST_Point(13.30, 52.50), 2, 1, 1, 1);

INSERT INTO routing_edges (source, target, length_meters, cost_length, geom, name, highway, surface, maxspeed, popularity_score) VALUES
(1, 2, 5000.0, 5000.0, ST_MakeLine(ARRAY[ST_Point(13.30, 52.54), ST_Point(13.35, 52.54)]), 'Main Street', 'primary', 'asphalt', 60, 50),
(2, 3, 2200.0, 2200.0, ST_MakeLine(ARRAY[ST_Point(13.35, 52.54), ST_Point(13.40, 52.52)]), 'Secondary Road', 'secondary', 'asphalt', 50, 30),
(3, 4, 2200.0, 2200.0, ST_MakeLine(ARRAY[ST_Point(13.40, 52.52), ST_Point(13.30, 52.50)]), 'Residential St', 'residential', 'asphalt', 40, 15);

SELECT COUNT(*) as vertex_count FROM routing_vertices;
SELECT COUNT(*) as edge_count FROM routing_edges;
