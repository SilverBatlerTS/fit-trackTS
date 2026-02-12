# OSM Download Script for FitTrack
# Downloads OpenStreetMap extracts from Geofabrik
# Usage: .\scripts\download_osm.ps1 -Region berlin -Format pbf

param(
    [Parameter(Mandatory=$true)]
    [ValidateSet('berlin', 'germany', 'europe', 'north-america')]
    [string]$Region,
    
    [Parameter(Mandatory=$false)]
    [ValidateSet('pbf', 'osm')]
    [string]$Format = 'pbf'
)

# Force germany for osm format due to berlin XML unavailability
$LocalDir = "data/osm"
if ($Region -eq 'berlin' -and $Format -eq 'osm') {
    Write-Host "WARNING: berlin XML not available on Geofabrik. Using BBBike extract for Berlin."
    $BaseUrl = "https://extract.bbbike.org"
    $Regions = @{
        'berlin' = @{ url = '/berlin'; size = '~80MB'; desc = 'Berlin city (BBBike)' }
    }
    $Config = $Regions['berlin']
    $Filename = "berlin-latest.osm.bz2"
    $FilePath = Join-Path $LocalDir $Filename
    $DownloadUrl = "$BaseUrl$($Config.url)/berlin-latest.osm.bz2"
} else {
    $BaseUrl = "https://download.geofabrik.de"
    $Regions = @{
        'berlin' = @{ url = '/europe/germany/berlin-latest'; size = '~60MB'; desc = 'Berlin city' }
        'germany' = @{ url = '/europe/germany-latest'; size = '~900MB'; desc = 'Entire Germany' }
        'europe' = @{ url = '/europe-latest'; size = '~25GB'; desc = 'Entire Europe' }
        'north-america' = @{ url = '/north-america-latest'; size = '~11GB'; desc = 'North America' }
    }
    $Config = $Regions[$Region]
    $Filename = if ($Format -eq 'pbf') { "$Region-latest.osm.pbf" } elseif ($Format -eq 'osm') { "$Region-latest.osm.bz2" } else { "$Region-latest.$Format" }
    $FilePath = Join-Path $LocalDir $Filename
    $DownloadUrl = if ($Format -eq 'pbf') { "$BaseUrl$($Config.url).osm.pbf" } elseif ($Format -eq 'osm') { "$BaseUrl$($Config.url).osm.bz2" } else { "$BaseUrl$($Config.url).$Format" }
}

# Ensure directory exists
if (-not (Test-Path $LocalDir)) {
    New-Item -ItemType Directory -Path $LocalDir -Force | Out-Null
    Write-Host "[OK] Created directory: $LocalDir"
}

# Check if file already exists
if (Test-Path $FilePath) {
    Write-Host "[OK] $Filename already exists at $FilePath"
    $Response = Read-Host "Download anyway? (y/n)"
    if ($Response -ne 'y') {
        Write-Host "Using existing file: $FilePath"
        exit 0
    }
}

# Download the file
Write-Host "Downloading $Region OSM data ($($Config.size))..."
Write-Host "URL: $DownloadUrl"
Write-Host "Destination: $FilePath"
Write-Host ""

try {
    $ProgressPreference = 'Continue'
    Invoke-WebRequest -Uri $DownloadUrl -OutFile $FilePath -UseBasicParsing
    
    # Verify file
    if (Test-Path $FilePath) {
        $FileSize = (Get-Item $FilePath).Length
        $SizeMB = [math]::Round($FileSize / 1MB, 2)
        Write-Host "[OK] Download completed: $FilePath ($SizeMB MB)"
        exit 0
    } else {
        Write-Host "[ERROR] Download failed: file not created"
        exit 1
    }
}
catch {
    Write-Host "[ERROR] Download error: $_"
    exit 1
}
