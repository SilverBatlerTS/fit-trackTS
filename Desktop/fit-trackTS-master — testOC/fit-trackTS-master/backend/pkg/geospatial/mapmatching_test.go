package geospatial

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSnapPointToSegment(t *testing.T) {
	tests := []struct {
		name     string
		point    Point
		segment  EdgeSegment
		expected Point
		distMin  float64
		distMax  float64
	}{
		{
			name:  "horizontal line, point above middle",
			point: Point{Lon: 0.5, Lat: 0.5},
			segment: EdgeSegment{
				Start: Point{Lon: 0, Lat: 0},
				End:   Point{Lon: 1, Lat: 0},
			},
			expected: Point{Lon: 0.5, Lat: 0},
			distMin:  50000,
			distMax:  60000,
		},
		{
			name:  "point at segment start",
			point: Point{Lon: 0, Lat: 0},
			segment: EdgeSegment{
				Start: Point{Lon: 0, Lat: 0},
				End:   Point{Lon: 1, Lat: 0},
			},
			expected: Point{Lon: 0, Lat: 0},
			distMin:  0,
			distMax:  0,
		},
		{
			name:  "point at segment end",
			point: Point{Lon: 1, Lat: 0},
			segment: EdgeSegment{
				Start: Point{Lon: 0, Lat: 0},
				End:   Point{Lon: 1, Lat: 0},
			},
			expected: Point{Lon: 1, Lat: 0},
			distMin:  0,
			distMax:  0,
		},
		{
			name:  "point beyond segment start (clamped)",
			point: Point{Lon: -0.5, Lat: 0},
			segment: EdgeSegment{
				Start: Point{Lon: 0, Lat: 0},
				End:   Point{Lon: 1, Lat: 0},
			},
			expected: Point{Lon: 0, Lat: 0},
			distMin:  50000,
			distMax:  60000,
		},
		{
			name:  "point beyond segment end (clamped)",
			point: Point{Lon: 1.5, Lat: 0},
			segment: EdgeSegment{
				Start: Point{Lon: 0, Lat: 0},
				End:   Point{Lon: 1, Lat: 0},
			},
			expected: Point{Lon: 1, Lat: 0},
			distMin:  50000,
			distMax:  60000,
		},
		{
			name:  "vertical line",
			point: Point{Lon: 0.5, Lat: 0.5},
			segment: EdgeSegment{
				Start: Point{Lon: 0, Lat: 0},
				End:   Point{Lon: 0, Lat: 1},
			},
			expected: Point{Lon: 0, Lat: 0.5},
			distMin:  50000,
			distMax:  60000,
		},
		{
			name:  "zero length segment",
			point: Point{Lon: 0.5, Lat: 0.5},
			segment: EdgeSegment{
				Start: Point{Lon: 0, Lat: 0},
				End:   Point{Lon: 0, Lat: 0},
			},
			expected: Point{Lon: 0, Lat: 0},
			distMin:  70000,
			distMax:  80000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapped, distance := SnapPointToSegment(tt.point, tt.segment)
			assert.InDelta(t, tt.expected.Lon, snapped.Lon, 0.01)
			assert.InDelta(t, tt.expected.Lat, snapped.Lat, 0.01)
			assert.GreaterOrEqual(t, distance, tt.distMin)
			assert.LessOrEqual(t, distance, tt.distMax)
		})
	}
}

func TestHaversineDistance(t *testing.T) {
	tests := []struct {
		name     string
		p1       Point
		p2       Point
		expected float64
		delta    float64
	}{
		{
			name:     "same point",
			p1:       Point{Lon: 0, Lat: 0},
			p2:       Point{Lon: 0, Lat: 0},
			expected: 0,
			delta:    0,
		},
		{
			name:     "1 degree longitude at equator",
			p1:       Point{Lon: 0, Lat: 0},
			p2:       Point{Lon: 1, Lat: 0},
			expected: 111195,
			delta:    100,
		},
		{
			name:     "1 degree latitude",
			p1:       Point{Lon: 0, Lat: 0},
			p2:       Point{Lon: 0, Lat: 1},
			expected: 111195,
			delta:    100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			distance := haversineDistance(tt.p1, tt.p2)
			assert.InDelta(t, tt.expected, distance, tt.delta)
		})
	}
}

func TestCalculateBearing(t *testing.T) {
	tests := []struct {
		name     string
		from     Point
		to       Point
		expected float64
		delta    float64
	}{
		{
			name:     "east",
			from:     Point{Lon: 0, Lat: 0},
			to:       Point{Lon: 1, Lat: 0},
			expected: 90,
			delta:    1,
		},
		{
			name:     "north",
			from:     Point{Lon: 0, Lat: 0},
			to:       Point{Lon: 0, Lat: 1},
			expected: 0,
			delta:    1,
		},
		{
			name:     "south",
			from:     Point{Lon: 0, Lat: 1},
			to:       Point{Lon: 0, Lat: 0},
			expected: 180,
			delta:    1,
		},
		{
			name:     "west",
			from:     Point{Lon: 1, Lat: 0},
			to:       Point{Lon: 0, Lat: 0},
			expected: 270,
			delta:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bearing := CalculateBearing(tt.from, tt.to)
			assert.InDelta(t, tt.expected, bearing, tt.delta)
		})
	}
}

func TestBearingDifference(t *testing.T) {
	tests := []struct {
		name     string
		bearing1 float64
		bearing2 float64
		expected float64
		delta    float64
	}{
		{"same", 90, 90, 0, 0},
		{"45 degrees", 0, 45, 45, 0},
		{"wrapping", 0, 350, 10, 0},
		{"opposite", 0, 180, 180, 0},
		{"full circle", 0, 360, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diff := BearingDifference(tt.bearing1, tt.bearing2)
			assert.InDelta(t, tt.expected, diff, tt.delta)
		})
	}
}

func TestMapMatchingConfigValidate(t *testing.T) {
	t.Run("default values", func(t *testing.T) {
		cfg := MapMatchingConfig{}
		cfg.Validate()
		assert.Equal(t, 50.0, cfg.MaxSearchRadius)
		assert.Equal(t, 2, cfg.MinPoints)
	})

	t.Run("custom values preserved", func(t *testing.T) {
		cfg := MapMatchingConfig{MaxSearchRadius: 100, MinPoints: 5}
		cfg.Validate()
		assert.Equal(t, 100.0, cfg.MaxSearchRadius)
		assert.Equal(t, 5, cfg.MinPoints)
	})
}

func TestValidateQuality(t *testing.T) {
	tests := []struct {
		name        string
		result      MapMatchResult
		shouldError bool
	}{
		{
			name: "no successful matches",
			result: MapMatchResult{
				SuccessCount: 0,
				FailureCount: 10,
				AverageError: 50,
			},
			shouldError: true,
		},
		{
			name: "low success rate",
			result: MapMatchResult{
				SuccessCount: 1,
				FailureCount: 9,
				AverageError: 30,
			},
			shouldError: true,
		},
		{
			name: "high error",
			result: MapMatchResult{
				SuccessCount: 8,
				FailureCount: 2,
				AverageError: 150,
			},
			shouldError: true,
		},
		{
			name: "valid quality",
			result: MapMatchResult{
				SuccessCount: 8,
				FailureCount: 2,
				AverageError: 30,
			},
			shouldError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.result.ValidateQuality()
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCalculateSegmentLength(t *testing.T) {
	t.Run("single point", func(t *testing.T) {
		length := CalculateSegmentLength([]Point{{Lon: 0, Lat: 0}})
		assert.Equal(t, 0.0, length)
	})

	t.Run("two points", func(t *testing.T) {
		points := []Point{
			{Lon: 0, Lat: 0},
			{Lon: 1, Lat: 0},
		}
		length := CalculateSegmentLength(points)
		assert.InDelta(t, 111195, length, 100)
	})

	t.Run("three points", func(t *testing.T) {
		points := []Point{
			{Lon: 0, Lat: 0},
			{Lon: 1, Lat: 0},
			{Lon: 2, Lat: 0},
		}
		length := CalculateSegmentLength(points)
		assert.InDelta(t, 222390, length, 200)
	})
}
