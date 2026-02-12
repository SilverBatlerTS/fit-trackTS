-- Synthetic Routing Data for Testing
DELETE FROM routing_edges;
DELETE FROM routing_vertices;
ALTER SEQUENCE routing_vertices_id_seq RESTART WITH 1;
ALTER SEQUENCE routing_edges_id_seq RESTART WITH 1;

INSERT INTO routing_vertices (geom, cnt, chk, ein, eout) VALUES
(ST_PointZ(13.30, 52.54, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.35, 52.54, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.40, 52.54, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.45, 52.54, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.30, 52.52, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.35, 52.52, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.40, 52.52, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.45, 52.52, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.30, 52.50, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.35, 52.50, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.40, 52.50, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.45, 52.50, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.30, 52.48, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.35, 52.48, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.40, 52.48, 0)::geometry(POINT, 4326), 2, 1, 1, 1),
(ST_PointZ(13.45, 52.48, 0)::geometry(POINT, 4326), 2, 1, 1, 1);

INSERT INTO routing_edges (source, target, length_meters, cost_length, geom, osm_id, name, highway, surface, maxspeed, popularity_score) VALUES
(1, 5, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.30, 52.54, 0), ST_PointZ(13.30, 52.52, 0)]), 1001, 'Straße 1 Nord', 'residential', 'asphalt', 50, 5),
(5, 9, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.30, 52.52, 0), ST_PointZ(13.30, 52.50, 0)]), 1002, 'Straße 1 Mitte', 'residential', 'asphalt', 50, 8),
(9, 13, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.30, 52.50, 0), ST_PointZ(13.30, 52.48, 0)]), 1003, 'Straße 1 Süd', 'residential', 'asphalt', 50, 3),
(2, 6, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.35, 52.54, 0), ST_PointZ(13.35, 52.52, 0)]), 2001, 'Straße 2 Nord', 'residential', 'asphalt', 50, 12),
(6, 10, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.35, 52.52, 0), ST_PointZ(13.35, 52.50, 0)]), 2002, 'Straße 2 Mitte', 'residential', 'asphalt', 50, 15),
(10, 14, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.35, 52.50, 0), ST_PointZ(13.35, 52.48, 0)]), 2003, 'Straße 2 Süd', 'residential', 'asphalt', 50, 10),
(3, 7, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.40, 52.54, 0), ST_PointZ(13.40, 52.52, 0)]), 3001, 'Hauptstraße Nord', 'primary', 'asphalt', 60, 45),
(7, 11, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.40, 52.52, 0), ST_PointZ(13.40, 52.50, 0)]), 3002, 'Hauptstraße Mitte', 'primary', 'asphalt', 60, 50),
(11, 15, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.40, 52.50, 0), ST_PointZ(13.40, 52.48, 0)]), 3003, 'Hauptstraße Süd', 'primary', 'asphalt', 60, 40),
(4, 8, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.45, 52.54, 0), ST_PointZ(13.45, 52.52, 0)]), 4001, 'Straße 4 Nord', 'residential', 'asphalt', 50, 6),
(8, 12, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.45, 52.52, 0), ST_PointZ(13.45, 52.50, 0)]), 4002, 'Straße 4 Mitte', 'residential', 'asphalt', 50, 9),
(12, 16, 220.0, 220.0, ST_MakeLine(ARRAY[ST_PointZ(13.45, 52.50, 0), ST_PointZ(13.45, 52.48, 0)]), 4003, 'Straße 4 Süd', 'residential', 'asphalt', 50, 4),
(1, 2, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.30, 52.54, 0), ST_PointZ(13.35, 52.54, 0)]), 5001, 'Boulevard Nord A', 'secondary', 'asphalt', 60, 20),
(2, 3, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.35, 52.54, 0), ST_PointZ(13.40, 52.54, 0)]), 5002, 'Boulevard Nord B', 'secondary', 'asphalt', 60, 22),
(3, 4, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.40, 52.54, 0), ST_PointZ(13.45, 52.54, 0)]), 5003, 'Boulevard Nord C', 'secondary', 'asphalt', 60, 18),
(5, 6, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.30, 52.52, 0), ST_PointZ(13.35, 52.52, 0)]), 6001, 'Hauptallee West', 'primary', 'asphalt', 60, 35),
(6, 7, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.35, 52.52, 0), ST_PointZ(13.40, 52.52, 0)]), 6002, 'Hauptallee Mitte', 'primary', 'asphalt', 60, 42),
(7, 8, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.40, 52.52, 0), ST_PointZ(13.45, 52.52, 0)]), 6003, 'Hauptallee Ost', 'primary', 'asphalt', 60, 38),
(9, 10, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.30, 52.50, 0), ST_PointZ(13.35, 52.50, 0)]), 7001, 'Allee Süd A', 'secondary', 'asphalt', 50, 25),
(10, 11, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.35, 52.50, 0), ST_PointZ(13.40, 52.50, 0)]), 7002, 'Allee Süd B', 'secondary', 'asphalt', 50, 28),
(11, 12, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.40, 52.50, 0), ST_PointZ(13.45, 52.50, 0)]), 7003, 'Allee Süd C', 'secondary', 'asphalt', 50, 23),
(13, 14, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.30, 52.48, 0), ST_PointZ(13.35, 52.48, 0)]), 8001, 'Straße Süd A', 'residential', 'asphalt', 50, 7),
(14, 15, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.35, 52.48, 0), ST_PointZ(13.40, 52.48, 0)]), 8002, 'Straße Süd B', 'residential', 'asphalt', 50, 11),
(15, 16, 500.0, 500.0, ST_MakeLine(ARRAY[ST_PointZ(13.40, 52.48, 0), ST_PointZ(13.45, 52.48, 0)]), 8003, 'Straße Süd C', 'residential', 'asphalt', 50, 9),
(6, 9, 280.0, 280.0, ST_MakeLine(ARRAY[ST_PointZ(13.35, 52.52, 0), ST_PointZ(13.30, 52.50, 0)]), 9001, 'Querstraße 1', 'tertiary', 'asphalt', 40, 16),
(7, 10, 280.0, 280.0, ST_MakeLine(ARRAY[ST_PointZ(13.40, 52.52, 0), ST_PointZ(13.35, 52.50, 0)]), 9002, 'Querstraße 2', 'tertiary', 'asphalt', 40, 19),
(8, 11, 280.0, 280.0, ST_MakeLine(ARRAY[ST_PointZ(13.45, 52.52, 0), ST_PointZ(13.40, 52.50, 0)]), 9003, 'Querstraße 3', 'tertiary', 'asphalt', 40, 14);

SELECT COUNT(*) as edge_count FROM routing_edges;
SELECT COUNT(*) as vertex_count FROM routing_vertices;
