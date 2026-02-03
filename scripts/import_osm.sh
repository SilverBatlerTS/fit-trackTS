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

# Run osm2pgrouting
docker compose run --rm osm2pgrouting osm2pgrouting \
    -f "/data/$(basename $OSM_FILE)" \
    -d fittrack \
    -U fittrack \
    -W fittrack_dev_password \
    -H postgres

# Setup pgRouting topology and cost functions
echo "Setting up pgRouting topology and cost functions..."
docker compose exec postgres psql -U fittrack -d fittrack -f /docker-entrypoint-initdb.d/002_pgrouting_setup.sql

echo "OSM import completed successfully!"
echo "Next: Refresh materialized views if needed:"
echo "  docker compose exec postgres psql -U fittrack -d fittrack -c 'SELECT refresh_routing_views();'"
