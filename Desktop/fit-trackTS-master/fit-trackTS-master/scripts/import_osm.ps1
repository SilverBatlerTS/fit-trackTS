# OSM Import Script for FitTrack (Windows PowerShell)
# Imports OSM data using osm2pgsql and builds pgRouting graph
# Usage: .\scripts\import_osm.ps1 -OsmFile "data/osm/berlin-latest.osm.pbf"

param(
    [Parameter(Mandatory=$true)]
    [string]$OsmFile,
    
    [Parameter(Mandatory=$false)]
    [string]$DbHost = "postgres",
    
    [Parameter(Mandatory=$false)]
    [string]$DbUser = "fittrack",
    
    [Parameter(Mandatory=$false)]
    [string]$DbPassword = "fittrack_dev_password",
    
    [Parameter(Mandatory=$false)]
    [string]$DbName = "fittrack"
)

$ErrorActionPreference = 'Stop'

# Verify OSM file exists
if (-not (Test-Path $OsmFile)) {
    Write-Host "✗ Error: OSM file not found: $OsmFile"
    exit 1
}

$OsmFilename = Split-Path $OsmFile -Leaf
Write-Host "Starting OSM import..."
Write-Host "  File: $OsmFile"
Write-Host "  Size: $((Get-Item $OsmFile).Length / 1MB | ForEach-Object {[math]::Round($_, 2)}) MB"
Write-Host ""

# Step 1: Run osm2pgsql
Write-Host "[1/4] Running osm2pgsql (PBF -> PostGIS)..."

# Copy file to ensure it's accessible to Docker
$DataDir = "data/osm"
if (-not (Test-Path $DataDir)) {
    New-Item -ItemType Directory -Path $DataDir -Force | Out-Null
}

# If file is not in data/osm, copy it
$TargetPath = "$DataDir/$OsmFilename"
if (-not (Test-Path $TargetPath)) {
    Copy-Item $OsmFile $TargetPath -Force
    Write-Host "  OK: Copied OSM file to $DataDir"
} else {
    Write-Host "  OK: OSM file already in $DataDir"
}

Write-Host "  Dropping existing osm2pgsql tables (if any)..."
docker compose exec -T postgres psql -U $DbUser -d $DbName -v ON_ERROR_STOP=1 -c "DROP TABLE IF EXISTS planet_osm_point CASCADE; DROP TABLE IF EXISTS planet_osm_line CASCADE; DROP TABLE IF EXISTS planet_osm_polygon CASCADE; DROP TABLE IF EXISTS planet_osm_roads CASCADE;"

Write-Host "  Running osm2pgsql container..."
docker compose --profile tools run --rm -e PGPASSWORD=$DbPassword osm2pgsql `
    osm2pgsql --create --slim --hstore --cache 2000 --database $DbName --username $DbUser --host $DbHost --port 5432 "/data/$OsmFilename"
if ($LASTEXITCODE -ne 0) {
    Write-Host "  ERROR: osm2pgsql failed (exit=$LASTEXITCODE)"
    exit 1
}
Write-Host "  OK: osm2pgsql completed successfully"

# Step 2: Build routing graph tables
Write-Host ""
Write-Host "[2/4] Building routing graph (routing_edges/routing_vertices)..."
docker compose exec -T postgres psql -U $DbUser -d $DbName -v ON_ERROR_STOP=1 -f /scripts/build_routing_from_osm2pgsql.sql
if ($LASTEXITCODE -ne 0) {
    Write-Host "  ERROR: building routing graph failed (exit=$LASTEXITCODE)"
    exit 1
}
Write-Host "  OK: routing graph built"

# Step 3: Run pgRouting cost views setup SQL
Write-Host ""
Write-Host "[3/4] Setting up pgRouting cost views..."

docker compose exec -T postgres psql -U $DbUser -d $DbName -v ON_ERROR_STOP=1 -c "CREATE EXTENSION IF NOT EXISTS pgrouting;"
if ($LASTEXITCODE -ne 0) {
    Write-Host "  ERROR: failed to ensure pgrouting extension (exit=$LASTEXITCODE)"
    exit 1
}

docker compose exec -T postgres psql -U $DbUser -d $DbName -v ON_ERROR_STOP=1 -f /docker-entrypoint-initdb.d/002_pgrouting_setup.sql
if ($LASTEXITCODE -ne 0) {
    Write-Host "  ERROR: pgRouting setup failed (exit=$LASTEXITCODE)"
    exit 1
}
Write-Host "  OK: pgRouting setup completed"

# Step 4: Verify import
Write-Host ""
Write-Host "[4/4] Verifying import..."

$EdgeCount = $(docker compose exec -T postgres psql -U $DbUser -d $DbName -t -c "SELECT COUNT(*) FROM routing_edges;")
$VertexCount = $(docker compose exec -T postgres psql -U $DbUser -d $DbName -t -c "SELECT COUNT(*) FROM routing_vertices;")

$EdgeCount = [string]$EdgeCount
$VertexCount = [string]$VertexCount
$EdgeCount = $EdgeCount.Trim()
$VertexCount = $VertexCount.Trim()

$EdgeInt = 0
$VertexInt = 0
if (-not [int]::TryParse($EdgeCount, [ref]$EdgeInt)) { $EdgeInt = 0 }
if (-not [int]::TryParse($VertexCount, [ref]$VertexInt)) { $VertexInt = 0 }

if ($EdgeInt -le 0 -or $VertexInt -le 0) {
    Write-Host "  WARNING: Tables appear empty"
    Write-Host "    - Edges: $EdgeCount"
    Write-Host "    - Vertices: $VertexCount"
    exit 1
}

Write-Host "  OK: Import successful"
Write-Host "    - Edges: $EdgeCount"
Write-Host "    - Vertices: $VertexCount"

Write-Host ""
Write-Host "OSM import completed successfully"
