# Download OSM data for Berlin using Overpass API
# This is a lightweight alternative to downloading full PBF files

param(
    [Parameter(Mandatory=$true)]
    [string]$OutputDir = "./data/osm",
    [Parameter(Mandatory=$false)]
    [string]$BoundingBox = "52.3976,13.0411,52.6643,13.7612"  # Berlin bounding box: S,W,N,E
)

Write-Host "Загрузка данных OSM Berlin через Overpass API..."
Write-Host "Бокс: $BoundingBox"

# Create output directory if it doesn't exist
if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir | Out-Null
}

$OutputFile = Join-Path $OutputDir "berlin.osm"

# Overpass API URL for roads in Berlin
# Format: [bbox: south,west,north,east]
$OverpassQuery = @"
[bbox:$BoundingBox];
(
    way["highway"~"^(motorway|trunk|primary|secondary|tertiary|residential|living_street|pedestrian|path|cycleway|track|footway)$"]["area"<>"yes"];
    relation["type"="multipolygon"]["highway"~"^(motorway|trunk|primary|secondary|tertiary|residential|living_street|pedestrian|path|cycleway|track|footway)$"];
);
out geom;
"@

$OverpassUrl = "https://overpass-api.de/api/interpreter"

Write-Host "Отправка запроса к Overpass API..."
Write-Host "Размер данных может быть 5-20 МБ..."

try {
    $Uri = "$OverpassUrl?data=$(([System.Uri]::EscapeDataString($OverpassQuery)))"
    
    # Use Invoke-RestMethod to download
    Invoke-WebRequest -Uri $OverpassUrl `
        -Method Post `
        -Body $OverpassQuery `
        -OutFile $OutputFile `
        -TimeoutSec 600 `
        -UseBasicParsing
    
    if (Test-Path $OutputFile) {
        $Size = (Get-Item $OutputFile).Length / 1MB
        Write-Host "+++ Успешно загружено в $OutputFile ($([Math]::Round($Size, 2)) МБ)"
        exit 0
    } else {
        Write-Host "[ERROR] Файл не был создан"
        exit 1
    }
} catch {
    Write-Host "[ERROR] Ошибка загрузки: $_"
    exit 1
}
