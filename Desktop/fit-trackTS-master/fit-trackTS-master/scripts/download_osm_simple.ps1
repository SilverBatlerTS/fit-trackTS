param(
    [string]$Region = "berlin",
    [string]$Format = "pbf"
)

$Uri = "http://download.geofabrik.de/europe/germany/$Region-latest.$Format"
$OutputDir = "data/osm"
$OutputFile = Join-Path $OutputDir "$Region-latest.$Format"

if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null
}

Write-Host "Starting download from: $Uri"
Write-Host "Saving to: $OutputFile"

try {
    [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor [System.Net.SecurityProtocolType]::Tls12
    
    $ProgressPreference = 'Continue'
    Invoke-WebRequest -Uri $Uri -OutFile $OutputFile
    
    if (Test-Path $OutputFile) {
        $Size = (Get-Item $OutputFile).Length / 1MB
        Write-Host "[OK] Download complete: $OutputFile ($("{0:F2}" -f $Size) MB)"
    } else {
        Write-Host "[ERROR] File was not created"
    }
}
catch {
    Write-Host "[ERROR] Download failed: $($_.Exception.Message)"
}
