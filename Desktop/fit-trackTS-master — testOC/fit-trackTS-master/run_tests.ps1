# run_tests.ps1 — скрипт для запуска интеграционных тестов на Windows
# Использование: .\run_tests.ps1

param(
    [switch]$SkipDocker,
    [switch]$UnitOnly
)

$ErrorActionPreference = "Stop"

Write-Host "=== FitTrack Test Runner ===" -ForegroundColor Cyan

# Проверяем, запущен ли Docker Desktop
$dockerRunning = Get-Process "Docker Desktop" -ErrorAction SilentlyContinue
if (-not $dockerRunning) {
    Write-Host "Docker Desktop не запущен. Запустите Docker Desktop и повторите попытку." -ForegroundColor Red
    exit 1
}

# Проверяем доступность Docker
try {
    docker info 2>&1 | Out-Null
    Write-Host "Docker доступен" -ForegroundColor Green
} catch {
    Write-Host "Docker не доступен. Проверьте Docker Desktop." -ForegroundColor Red
    exit 1
}

if ($UnitOnly) {
    Write-Host "`n=== Запуск unit-тестов ===" -ForegroundColor Yellow
    Set-Location backend
    go test ./pkg/... ./internal/service/... -v -cover
    Set-Location ..
    Write-Host "`nUnit-тесты завершены" -ForegroundColor Green
    exit 0
}

if (-not $SkipDocker) {
    Write-Host "`n=== Запуск Docker контейнеров ===" -ForegroundColor Yellow
    docker compose up -d postgres redis
    
    Write-Host "Ожидание готовности PostgreSQL..." -ForegroundColor Yellow
    $maxRetries = 30
    $retries = 0
    while ($retries -lt $maxRetries) {
        $healthy = docker inspect --format='{{.State.Health.Status}}' fit-track-postgres 2>&1
        if ($healthy -eq "healthy") {
            Write-Host "PostgreSQL готов" -ForegroundColor Green
            break
        }
        Start-Sleep -Seconds 2
        $retries++
    }
    
    if ($retries -eq $maxRetries) {
        Write-Host "PostgreSQL не готов после $maxRetries попыток" -ForegroundColor Red
        exit 1
    }
}

Write-Host "`n=== Запуск интеграционных тестов ===" -ForegroundColor Yellow
Set-Location backend
$env:USE_LOCAL_DB = "true"
go test ./... -v -timeout 120s -cover
$testResult = $LASTEXITCODE
Set-Location ..

if (-not $SkipDocker) {
    Write-Host "`n=== Остановка Docker контейнеров ===" -ForegroundColor Yellow
    docker compose down
}

if ($testResult -eq 0) {
    Write-Host "`nВсе тесты прошли успешно!" -ForegroundColor Green
} else {
    Write-Host "`nНекоторые тесты не прошли" -ForegroundColor Red
    exit 1
}
