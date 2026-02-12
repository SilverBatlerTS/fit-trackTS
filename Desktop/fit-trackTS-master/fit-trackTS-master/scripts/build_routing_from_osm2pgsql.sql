BEGIN;

CREATE EXTENSION IF NOT EXISTS hstore;
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pgrouting;

DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public'
			AND c.relname = 'routing_edges'
			AND c.relkind = 'v'
	) THEN
		EXECUTE 'DROP VIEW public.routing_edges CASCADE';
	END IF;

	IF EXISTS (
		SELECT 1
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public'
			AND c.relname = 'routing_vertices'
			AND c.relkind = 'v'
	) THEN
		EXECUTE 'DROP VIEW public.routing_vertices CASCADE';
	END IF;
END $$;

CREATE TABLE IF NOT EXISTS routing_edges (
    id BIGSERIAL PRIMARY KEY,
    source BIGINT,
    target BIGINT,
    geom GEOMETRY(LINESTRING, 4326) NOT NULL,
    osm_id BIGINT,
    name TEXT,
    highway TEXT,
    surface TEXT,
    smoothness TEXT,
    lit BOOLEAN,
    maxspeed INTEGER,
    gradient DOUBLE PRECISION,
    length_meters DOUBLE PRECISION NOT NULL,
    cost_length DOUBLE PRECISION NOT NULL,
    reverse_cost DOUBLE PRECISION,
    popularity_score INTEGER DEFAULT 0,
    oneway TEXT,
    bicycle TEXT,
    foot TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_routing_edges_geom ON routing_edges USING GIST(geom);
CREATE INDEX IF NOT EXISTS idx_routing_edges_source ON routing_edges(source);
CREATE INDEX IF NOT EXISTS idx_routing_edges_target ON routing_edges(target);
CREATE INDEX IF NOT EXISTS idx_routing_edges_highway ON routing_edges(highway);

CREATE TABLE IF NOT EXISTS routing_vertices (
    id BIGSERIAL PRIMARY KEY,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    cnt INTEGER,
    chk INTEGER,
    ein INTEGER,
    eout INTEGER
);

CREATE INDEX IF NOT EXISTS idx_routing_vertices_geom ON routing_vertices USING GIST(geom);

TRUNCATE TABLE routing_edges RESTART IDENTITY;
TRUNCATE TABLE routing_vertices RESTART IDENTITY;

INSERT INTO routing_edges (
    osm_id,
    name,
    highway,
    surface,
    smoothness,
    lit,
    maxspeed,
    gradient,
    length_meters,
    cost_length,
    reverse_cost,
    popularity_score,
    oneway,
    bicycle,
    foot,
    geom
)
WITH base AS (
    SELECT
        l.osm_id,
        l.name,
        l.highway,
        l.tags,
        ST_Transform(
            CASE
                WHEN GeometryType(l.way) = 'MULTILINESTRING' THEN ST_LineMerge(l.way)
                ELSE l.way
            END,
            4326
        ) AS geom
    FROM planet_osm_line l
    WHERE l.highway IS NOT NULL
      AND GeometryType(
            CASE
                WHEN GeometryType(l.way) = 'MULTILINESTRING' THEN ST_LineMerge(l.way)
                ELSE l.way
            END
          ) IN ('LINESTRING', 'MULTILINESTRING')
), seg AS (
    SELECT
        b.osm_id,
        b.name,
        b.highway,
        b.tags,
        ST_MakeLine(ST_PointN(b.geom, i), ST_PointN(b.geom, i + 1)) AS geom
    FROM base b
    JOIN LATERAL generate_series(1, GREATEST(ST_NPoints(b.geom) - 1, 0)) AS i ON TRUE
    WHERE ST_NPoints(b.geom) >= 2
)
SELECT
    s.osm_id,
    s.name,
    s.highway,
    NULLIF((s.tags -> 'surface'), '') AS surface,
    NULLIF((s.tags -> 'smoothness'), '') AS smoothness,
    CASE
        WHEN (s.tags -> 'lit') IN ('yes', 'true', '1') THEN TRUE
        WHEN (s.tags -> 'lit') IN ('no', 'false', '0') THEN FALSE
        ELSE NULL
    END AS lit,
    NULLIF(regexp_replace(COALESCE(s.tags -> 'maxspeed', ''), '[^0-9]', '', 'g'), '')::INT AS maxspeed,
    0 AS gradient,
    ST_Length(s.geom::geography) AS length_meters,
    ST_Length(s.geom::geography) AS cost_length,
    NULL AS reverse_cost,
    0 AS popularity_score,
    NULLIF((s.tags -> 'oneway'), '') AS oneway,
    NULLIF((s.tags -> 'bicycle'), '') AS bicycle,
    NULLIF((s.tags -> 'foot'), '') AS foot,
    s.geom AS geom
FROM seg s
WHERE GeometryType(s.geom) = 'LINESTRING'
  AND ST_NPoints(s.geom) = 2;

-- Build topology (source/target) manually (pgr_createTopology is not available in this image)
DROP TABLE IF EXISTS routing_nodes;
CREATE TABLE routing_nodes (
    id BIGSERIAL PRIMARY KEY,
    geom GEOMETRY(POINT, 4326) NOT NULL
);

-- Snap endpoints to a small grid so identical endpoints deduplicate
INSERT INTO routing_nodes (geom)
SELECT DISTINCT pt
FROM (
    SELECT ST_SnapToGrid(ST_StartPoint(geom), 0.00001) AS pt FROM routing_edges
    UNION ALL
    SELECT ST_SnapToGrid(ST_EndPoint(geom), 0.00001) AS pt FROM routing_edges
) q
WHERE pt IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_routing_nodes_geom ON routing_nodes USING GIST(geom);

UPDATE routing_edges e
SET source = n.id
FROM routing_nodes n
WHERE ST_SnapToGrid(ST_StartPoint(e.geom), 0.00001) = n.geom;

UPDATE routing_edges e
SET target = n.id
FROM routing_nodes n
WHERE ST_SnapToGrid(ST_EndPoint(e.geom), 0.00001) = n.geom;

-- Fill routing_vertices with basic degree counts
INSERT INTO routing_vertices (id, geom, cnt, chk, ein, eout)
SELECT
    n.id,
    n.geom,
    COALESCE(src.cnt, 0) + COALESCE(tgt.cnt, 0) AS cnt,
    0 AS chk,
    COALESCE(tgt.cnt, 0) AS ein,
    COALESCE(src.cnt, 0) AS eout
FROM routing_nodes n
LEFT JOIN (
    SELECT source AS id, COUNT(*)::INT AS cnt
    FROM routing_edges
    WHERE source IS NOT NULL
    GROUP BY source
) src ON src.id = n.id
LEFT JOIN (
    SELECT target AS id, COUNT(*)::INT AS cnt
    FROM routing_edges
    WHERE target IS NOT NULL
    GROUP BY target
) tgt ON tgt.id = n.id;

COMMIT;
