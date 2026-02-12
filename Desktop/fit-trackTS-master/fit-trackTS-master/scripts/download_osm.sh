#!/bin/bash
# OSM Download Script for FitTrack (Linux/Mac)
# Downloads OpenStreetMap extracts from Geofabrik
# Usage: ./scripts/download_osm.sh <region> [format]
# Regions: berlin, germany, europe, north-america

set -e

REGION=${1:-berlin}
FORMAT=${2:-pbf}
BASE_URL="http://download.geofabrik.de"
DATA_DIR="data/osm"

# Region configurations
declare -A REGIONS=(
    [berlin]="eu:de:be:Berlin:60MB"
    [germany]="eu:de:Germany:900MB"
    [europe]="eu:Europe:25GB"
    [north-america]="na:NA:North America:11GB"
)

# Validate region
if [[ ! -v REGIONS[$REGION] ]]; then
    echo "✗ Invalid region: $REGION"
    echo "Available regions: berlin germany europe north-america"
    exit 1
fi

IFS=':' read -r -a CONFIG <<< "${REGIONS[$REGION]}"
DESC="${CONFIG[2]} (${CONFIG[3]})"

echo "FitTrack OSM Downloader"
echo "======================="
echo ""
echo "Region: $REGION"
echo "Description: $DESC"
echo "Format: $FORMAT"
echo ""

# Create data directory if needed
mkdir -p "$DATA_DIR"

# Construct URL based on region
case "$REGION" in
    berlin)
        URL="$BASE_URL/europe/germany/berlin-latest.$FORMAT"
        ;;
    germany)
        URL="$BASE_URL/europe/germany-latest.$FORMAT"
        ;;
    europe)
        URL="$BASE_URL/europe-latest.$FORMAT"
        ;;
    north-america)
        URL="$BASE_URL/north-america-latest.$FORMAT"
        ;;
esac

FILENAME="$REGION-latest.$FORMAT"
FILEPATH="$DATA_DIR/$FILENAME"

echo "URL: $URL"
echo "Target: $FILEPATH"
echo ""

# Check if file already exists
if [ -f "$FILEPATH" ]; then
    EXISTING_SIZE=$(du -h "$FILEPATH" | cut -f1)
    echo "✓ File already exists: $FILEPATH ($EXISTING_SIZE)"
    read -p "Download again? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Using existing file."
        exit 0
    fi
fi

# Download the file
echo "Downloading $REGION OSM data ($DESC)..."
echo "(This may take several minutes depending on file size)"
echo ""

if command -v wget &> /dev/null; then
    # Use wget if available
    wget -O "$FILEPATH" "$URL"
elif command -v curl &> /dev/null; then
    # Use curl if wget not available
    curl -L -o "$FILEPATH" "$URL"
else
    echo "✗ Error: Neither wget nor curl found. Please install one."
    exit 1
fi

# Verify download
if [ -f "$FILEPATH" ]; then
    FILE_SIZE=$(du -h "$FILEPATH" | cut -f1)
    FILE_SIZE_BYTES=$(stat -f%z "$FILEPATH" 2>/dev/null || stat -c%s "$FILEPATH")
    
    if [ "$FILE_SIZE_BYTES" -gt 1000000 ]; then  # More than 1MB
        echo ""
        echo "✓ Download completed: $FILEPATH ($FILE_SIZE)"
        exit 0
    else
        echo "✗ Download failed: file is too small ($FILE_SIZE)"
        rm "$FILEPATH"
        exit 1
    fi
else
    echo "✗ Download failed: file not created"
    exit 1
fi
