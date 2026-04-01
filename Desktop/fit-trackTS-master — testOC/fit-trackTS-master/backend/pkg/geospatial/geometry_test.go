package geospatial

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateElevationGainLoss(t *testing.T) {
	tests := []struct {
		name       string
		elevations []float64
		gain       float64
		loss       float64
	}{
		{
			name:       "empty",
			elevations: []float64{},
			gain:       0,
			loss:       0,
		},
		{
			name:       "single point",
			elevations: []float64{100},
			gain:       0,
			loss:       0,
		},
		{
			name:       "flat",
			elevations: []float64{100, 100, 100},
			gain:       0,
			loss:       0,
		},
		{
			name:       "uphill only",
			elevations: []float64{100, 110, 120},
			gain:       20,
			loss:       0,
		},
		{
			name:       "downhill only",
			elevations: []float64{120, 110, 100},
			gain:       0,
			loss:       20,
		},
		{
			name:       "mixed",
			elevations: []float64{100, 110, 105, 115},
			gain:       20,
			loss:       5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gain, loss := CalculateElevationGainLoss(tt.elevations)
			assert.InDelta(t, tt.gain, gain, 0.01)
			assert.InDelta(t, tt.loss, loss, 0.01)
		})
	}
}

func TestCalculateDistance(t *testing.T) {
	tests := []struct {
		name     string
		points   []Point
		expected float64
		delta    float64
	}{
		{
			name:     "empty",
			points:   []Point{},
			expected: 0,
			delta:    0,
		},
		{
			name:     "single point",
			points:   []Point{{Lon: 0, Lat: 0}},
			expected: 0,
			delta:    0,
		},
		{
			name: "two points 1 degree",
			points: []Point{
				{Lon: 0, Lat: 0},
				{Lon: 1, Lat: 0},
			},
			expected: 111195,
			delta:    100,
		},
		{
			name: "three points",
			points: []Point{
				{Lon: 0, Lat: 0},
				{Lon: 1, Lat: 0},
				{Lon: 2, Lat: 0},
			},
			expected: 222390,
			delta:    200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			distance := CalculateDistance(tt.points)
			assert.InDelta(t, tt.expected, distance, tt.delta)
		})
	}
}

func TestPointIsValid(t *testing.T) {
	tests := []struct {
		name     string
		point    Point
		expected bool
	}{
		{"valid zero", Point{0, 0}, true},
		{"valid positive", Point{90, 45}, true},
		{"valid negative", Point{-90, -45}, true},
		{"valid max", Point{180, 90}, true},
		{"valid min", Point{-180, -90}, true},
		{"invalid lon high", Point{181, 0}, false},
		{"invalid lon low", Point{-181, 0}, false},
		{"invalid lat high", Point{0, 91}, false},
		{"invalid lat low", Point{0, -91}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.point.IsValid())
		})
	}
}
