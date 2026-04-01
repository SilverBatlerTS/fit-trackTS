package parser

import (
	"testing"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFITParser_EmptyFile tests parsing an empty FIT file
func TestFITParser_EmptyFile(t *testing.T) {
	parser := &FITParser{}
	fileData := []byte{}

	_, err := parser.Parse(fileData)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "пустой")
}

// TestFITParser_InvalidData tests parsing invalid FIT data
func TestFITParser_InvalidData(t *testing.T) {
	parser := &FITParser{}
	fileData := []byte("invalid fit data")

	_, err := parser.Parse(fileData)
	assert.Error(t, err)
}

// TestParseActivity_SupportsAllFormats tests that ParseActivity factory function works
func TestParseActivity_SupportsAllFormats(t *testing.T) {
	tests := []struct {
		name     string
		fileType string
		data     []byte
		wantErr  bool
	}{
		{
			name:     "unsupported format",
			fileType: "unknown",
			data:     []byte{},
			wantErr:  true,
		},
		{
			name:     "fit format with invalid data",
			fileType: "fit",
			data:     []byte("invalid"),
			wantErr:  true,
		},
		{
			name:     "gpx format with invalid data",
			fileType: "gpx",
			data:     []byte("invalid"),
			wantErr:  true,
		},
		{
			name:     "tcx format with invalid data",
			fileType: "tcx",
			data:     []byte("invalid"),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseActivity(tt.data, tt.fileType)
			if tt.wantErr {
				assert.Error(t, err)
			}
		})
	}
}

// TestConvertToActivity_ValidParsedActivity tests conversion from ParsedActivity to domain.Activity
func TestConvertToActivity_ValidParsedActivity(t *testing.T) {
	avgHR := 150
	maxWatts := 300
	avgSpeed := 25.5

	parsed := &ParsedActivity{
		SportType:       domain.SportTypeRoadBike,
		DistanceMeters:  10000,
		DurationSeconds: 1800, // 30 minutes
		AvgHeartRate:    &avgHR,
		MaxWatts:        &maxWatts,
		AvgSpeedKmh:     &avgSpeed,
		Points:          []geospatial.Point{},
		Elevations:      []float64{},
	}

	userID := "550e8400-e29b-41d4-a716-446655440000"
	activity, err := ConvertToActivity(parsed, userID, "test.fit", "fit")

	require.NoError(t, err)
	assert.NotNil(t, activity)
	assert.Equal(t, domain.SportTypeRoadBike, activity.SportType)
	assert.Equal(t, 10000.0, activity.DistanceMeters)
	assert.Equal(t, 1800, activity.DurationSeconds)
	assert.NotNil(t, activity.AvgHeartRate)
	assert.Equal(t, 150, *activity.AvgHeartRate)
	assert.Equal(t, "test.fit", activity.Name)
	assert.Equal(t, "fit", activity.FileType)
}

// TestConvertToActivity_CalculatesMetrics tests metric calculation in conversion
func TestConvertToActivity_CalculatesMetrics(t *testing.T) {
	tests := []struct {
		name             string
		parsed           *ParsedActivity
		expectedAvgSpeed float64
		shouldCalculate  bool
	}{
		{
			name: "has explicit avg speed",
			parsed: &ParsedActivity{
				DistanceMeters:  10000,
				DurationSeconds: 1800,
				AvgSpeedKmh:     func() *float64 { v := 20.0; return &v }(),
			},
			shouldCalculate: false,
		},
		{
			name: "calculates avg speed from distance and duration",
			parsed: &ParsedActivity{
				DistanceMeters:  10000,
				DurationSeconds: 1800,
				AvgSpeedKmh:     nil,
			},
			expectedAvgSpeed: 20.0, // (10 km) / (0.5 h) = 20 km/h
			shouldCalculate:  true,
		},
		{
			name: "no distance - no speed calculation",
			parsed: &ParsedActivity{
				DistanceMeters:  0,
				DurationSeconds: 1800,
				AvgSpeedKmh:     nil,
			},
			shouldCalculate: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := "550e8400-e29b-41d4-a716-446655440000"
			activity, err := ConvertToActivity(tt.parsed, userID, "test.fit", "fit")

			require.NoError(t, err)

			if tt.shouldCalculate && tt.expectedAvgSpeed > 0 {
				assert.NotNil(t, activity.AvgSpeedKmh)
				assert.InDelta(t, tt.expectedAvgSpeed, *activity.AvgSpeedKmh, 0.1)
			}
		})
	}
}

// TestConvertToActivity_SportTypeMapping tests sport type mapping
func TestConvertToActivity_SportTypeMapping(t *testing.T) {
	tests := []struct {
		name           string
		inputSportType domain.SportType
		expected       domain.SportType
	}{
		{
			name:           "road bike",
			inputSportType: domain.SportTypeRoadBike,
			expected:       domain.SportTypeRoadBike,
		},
		{
			name:           "mtb",
			inputSportType: domain.SportTypeMTB,
			expected:       domain.SportTypeMTB,
		},
		{
			name:           "running",
			inputSportType: domain.SportTypeRunning,
			expected:       domain.SportTypeRunning,
		},
		{
			name:           "other",
			inputSportType: domain.SportTypeOther,
			expected:       domain.SportTypeOther,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed := &ParsedActivity{
				SportType:  tt.inputSportType,
				Points:     []geospatial.Point{},
				Elevations: []float64{},
			}

			userID := "550e8400-e29b-41d4-a716-446655440000"
			activity, err := ConvertToActivity(parsed, userID, "test.fit", "fit")

			require.NoError(t, err)
			assert.Equal(t, tt.expected, activity.SportType)
		})
	}
}

// BenchmarkFITParser_Parse benchmarks FIT parsing performance
func BenchmarkFITParser_Parse(b *testing.B) {
	// Note: This would require actual FIT file data
	// For now, we'll skip this benchmark as it needs real data
	b.Skip("Skipping benchmark - requires actual FIT file data")
}

// TestConvertToActivity_NilParsedActivity tests conversion with nil ParsedActivity
func TestConvertToActivity_NilParsedActivity(t *testing.T) {
	userID := "550e8400-e29b-41d4-a716-446655440000"
	activity, err := ConvertToActivity(nil, userID, "test.fit", "fit")

	assert.Error(t, err)
	assert.Nil(t, activity)
}

// TestConvertToActivity_EmptyUserID tests conversion with empty user ID (panics)
func TestConvertToActivity_EmptyUserID(t *testing.T) {
	parsed := &ParsedActivity{
		SportType:  domain.SportTypeOther,
		Points:     []geospatial.Point{},
		Elevations: []float64{},
	}

	// Empty user ID causes panic in uuid.MustParse
	assert.Panics(t, func() {
		ConvertToActivity(parsed, "", "test.fit", "fit")
	})
}

// TestConvertToActivity_InvalidUserID tests conversion with invalid user ID (panics)
func TestConvertToActivity_InvalidUserID(t *testing.T) {
	parsed := &ParsedActivity{
		SportType:  domain.SportTypeOther,
		Points:     []geospatial.Point{},
		Elevations: []float64{},
	}

	// Invalid user ID causes panic in uuid.MustParse
	assert.Panics(t, func() {
		ConvertToActivity(parsed, "invalid-uuid", "test.fit", "fit")
	})
}

// TestConvertToActivity_WithElevationGainLoss tests elevation calculation
func TestConvertToActivity_WithElevationGainLoss(t *testing.T) {
	parsed := &ParsedActivity{
		SportType:       domain.SportTypeRoadBike,
		Points:          []geospatial.Point{},
		Elevations:      []float64{100, 110, 105, 115},
		DistanceMeters:  1000,
		DurationSeconds: 60,
	}

	userID := "550e8400-e29b-41d4-a716-446655440000"
	activity, err := ConvertToActivity(parsed, userID, "test.fit", "fit")

	require.NoError(t, err)
	assert.Equal(t, 20.0, activity.ElevationGainMeters) // 10 + 10
	assert.Equal(t, 5.0, activity.ElevationLossMeters)  // 5
}

// TestConvertToActivity_CalculatesDistanceFromPoints tests distance calculation
func TestConvertToActivity_CalculatesDistanceFromPoints(t *testing.T) {
	parsed := &ParsedActivity{
		SportType: domain.SportTypeRoadBike,
		Points: []geospatial.Point{
			{Lon: 0, Lat: 0},
			{Lon: 1, Lat: 0},
		},
		Elevations:      []float64{},
		DurationSeconds: 3600,
	}

	userID := "550e8400-e29b-41d4-a716-446655440000"
	activity, err := ConvertToActivity(parsed, userID, "test.fit", "fit")

	require.NoError(t, err)
	assert.Greater(t, activity.DistanceMeters, 100000.0) // ~111 km
}

// TestConvertToActivity_PreservesAllFields tests that all fields are copied
func TestConvertToActivity_PreservesAllFields(t *testing.T) {
	avgHR := 150
	maxHR := 180
	avgWatts := 200
	maxWatts := 300
	avgSpeed := 25.5
	maxSpeed := 45.0

	parsed := &ParsedActivity{
		SportType:           domain.SportTypeMTB,
		ActivityDate:        time.Date(2026, 2, 7, 10, 0, 0, 0, time.UTC),
		Points:              []geospatial.Point{},
		Elevations:          []float64{100, 110, 105, 115}, // Added elevations
		DistanceMeters:      5000,
		DurationSeconds:     1200,
		ElevationGainMeters: 100,
		ElevationLossMeters: 50,
		AvgHeartRate:        &avgHR,
		MaxHeartRate:        &maxHR,
		AvgWatts:            &avgWatts,
		MaxWatts:            &maxWatts,
		AvgSpeedKmh:         &avgSpeed,
		MaxSpeedKmh:         &maxSpeed,
	}

	userID := "550e8400-e29b-41d4-a716-446655440000"
	activity, err := ConvertToActivity(parsed, userID, "test.gpx", "gpx")

	require.NoError(t, err)
	assert.Equal(t, domain.SportTypeMTB, activity.SportType)
	assert.Equal(t, 5000.0, activity.DistanceMeters)
	assert.Equal(t, 1200, activity.DurationSeconds)
	assert.Equal(t, 20.0, activity.ElevationGainMeters) // Calculated from elevations
	assert.Equal(t, 5.0, activity.ElevationLossMeters)  // Calculated from elevations
	assert.Equal(t, &avgHR, activity.AvgHeartRate)
	assert.Equal(t, &maxHR, activity.MaxHeartRate)
	assert.Equal(t, &avgWatts, activity.AvgWatts)
	assert.Equal(t, &maxWatts, activity.MaxWatts)
	assert.Equal(t, &avgSpeed, activity.AvgSpeedKmh)
	assert.Equal(t, &maxSpeed, activity.MaxSpeedKmh)
	assert.Equal(t, "test.gpx", activity.Name)
	assert.Equal(t, "gpx", activity.FileType)
	assert.Equal(t, domain.ProcessingStatusCompleted, activity.ProcessingStatus)
}
