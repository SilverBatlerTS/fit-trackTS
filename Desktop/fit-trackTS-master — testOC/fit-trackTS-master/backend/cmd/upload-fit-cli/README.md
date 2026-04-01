# Activity Upload CLI

> **Краткое описание:** Go-based CLI utility for uploading FIT/GPX/TCX files to FitTrack API. Используется для загрузки активностей из командной строки.

Go-based CLI utility for uploading FIT/GPX/TCX files to FitTrack API.

## Building

```bash
cd backend
go build -o upload-fit ./cmd/upload-fit-cli/main.go
```

## Usage

```bash
./upload-fit -token <JWT_TOKEN> -file <PATH_TO_FILE> -sport <SPORT_TYPE> -name <ACTIVITY_NAME> -api <API_URL>
```

### Options

- `-token` (required): JWT authentication token from user login
- `-file` (required): Path to FIT/GPX/TCX file to upload
- `-sport` (optional): Sport type - `road_bike`, `mtb`, `running` (default: `road_bike`)
- `-name` (optional): Activity name (default: `Test Activity`)
- `-api` (optional): API endpoint URL (default: `http://localhost:8080/api/v1/activities/upload`)

### Examples

**Upload with minimal options:**
```bash
./upload-fit -token "eyJhbGci..." -file activity.fit
```

**Upload with all options:**
```bash
./upload-fit \
  -token "eyJhbGci..." \
  -file activity.gpx \
  -sport mtb \
  -name "Mountain Bike Ride" \
  -api "http://192.168.1.100:8080/api/v1/activities/upload"
```

**Upload to production:**
```bash
./upload-fit \
  -token "your-prod-token" \
  -file activity.fit \
  -sport road_bike \
  -name "Berlin Cycling" \
  -api "https://fittrack.example.com/api/v1/activities/upload"
```

## Getting JWT Token

1. Register user: `POST /api/v1/auth/register`
2. Login: `POST /api/v1/auth/login`
3. Copy `access_token` from response

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

## Response

```
Status: 202
Response: {"id":"uuid","user_id":"uuid","filename":"activity.fit","processing_status":"pending"}
```

Status codes:
- `202 Accepted` - File uploaded successfully, processing in background
- `400 Bad Request` - Invalid file format
- `401 Unauthorized` - Invalid or expired token
- `500 Internal Server Error` - Server error

## Architecture

The Go CLI tool sends a multipart/form-data POST request with:
- `file`: Binary FIT/GPX/TCX file
- `sport_type`: Sport type identifier
- `name`: Activity description

Backend processes asynchronously:
1. Parse file format
2. Extract GPS points
3. Map match to road network
4. Increment edge popularity scores
5. Update activity processing status
