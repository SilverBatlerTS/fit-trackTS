#!/bin/bash
# OSM Import Script for FitTrack
# Usage: ./scripts/import_osm.sh <path-to-osm-file>

set -e

OSM_FILE=$1
if [ -z "$OSM_FILE" ]; then
    echo "Usage: $0 <path-to-osm-file>"
    echo "Example: $0 data/osm/region.osm"
    exit 1
fi

if [ ! -f "$OSM_FILE" ]; then
    echo "Error: OSM file not found: $OSM_FILE"
    exit 1
fi

echo "Importing OSM data: $OSM_FILE"

# Copy OSM file to data/osm if not already there
if [[ "$OSM_FILE" != data/osm/* ]]; then
    cp "$OSM_FILE" data/osm/
    OSM_FILE="data/osm/$(basename $OSM_FILE)"
fi

echo "Running osm2pgsql (PBF -> PostGIS)..."
docker compose --profile tools run --rm -e PGPASSWORD=fittrack_dev_password osm2pgsql \
    osm2pgsql --create --slim --hstore --cache 2000 --database fittrack --username fittrack --host postgres --port 5432 "/data/$(basename $OSM_FILE)"

echo "Building routing graph (routing_edges/routing_vertices)..."
docker compose exec -T postgres psql -U fittrack -d fittrack -v ON_ERROR_STOP=1 -f /scripts/build_routing_from_osm2pgsql.sql

echo "Setting up pgRouting cost views..."
docker compose exec -T postgres psql -U fittrack -d fittrack -v ON_ERROR_STOP=1 -f /docker-entrypoint-initdb.d/002_pgrouting_setup.sql

echo "OSM import completed successfully!"
echo "Next: Refresh materialized views if needed:"
echo "  docker compose exec postgres psql -U fittrack -d fittrack -c 'SELECT refresh_routing_views();'"
