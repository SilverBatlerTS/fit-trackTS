package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
)

// MockRoutingRepository is a mock implementation of domain.RoutingRepository
type MockRoutingRepository struct {
	mock.Mock
}

func (m *MockRoutingRepository) GetEdgeByID(edgeID int64) (*domain.RoutingEdge, error) {
	args := m.Called(edgeID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RoutingEdge), args.Error(1)
}

func (m *MockRoutingRepository) GetEdgesNear(lon, lat float64, radiusMeters float64) ([]*domain.RoutingEdge, error) {
	args := m.Called(lon, lat, radiusMeters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.RoutingEdge), args.Error(1)
}

func (m *MockRoutingRepository) GetEdgesInBBox(minLon, minLat, maxLon, maxLat float64) ([]*domain.RoutingEdge, error) {
	args := m.Called(minLon, minLat, maxLon, maxLat)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.RoutingEdge), args.Error(1)
}

func (m *MockRoutingRepository) IncrementPopularityScore(edgeID int64) error {
	args := m.Called(edgeID)
	return args.Error(0)
}

func (m *MockRoutingRepository) IncrementPopularityScoreBatch(edgeIDs []int64) error {
	args := m.Called(edgeIDs)
	return args.Error(0)
}

func (m *MockRoutingRepository) GetHotEdges(limit, offset int) ([]*domain.RoutingEdge, error) {
	args := m.Called(limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.RoutingEdge), args.Error(1)
}

func (m *MockRoutingRepository) GetHeatmapTiles(minLon, minLat, maxLon, maxLat float64, zoomLevel int) ([]*domain.HeatmapTile, error) {
	args := m.Called(minLon, minLat, maxLon, maxLat, zoomLevel)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.HeatmapTile), args.Error(1)
}

func (m *MockRoutingRepository) GetVertexByID(vertexID int64) (*domain.RoutingVertex, error) {
	args := m.Called(vertexID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RoutingVertex), args.Error(1)
}

func (m *MockRoutingRepository) GetVerticesNear(lon, lat float64, radiusMeters float64) ([]*domain.RoutingVertex, error) {
	args := m.Called(lon, lat, radiusMeters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.RoutingVertex), args.Error(1)
}

// TestSnapPointToSegment tests the snap point to segment algorithm
func TestSnapPointToSegment(t *testing.T) {
	// Create a horizontal line segment from (0, 0) to (1, 0)
	segment := geospatial.EdgeSegment{
		ID:     1,
		Start:  geospatial.Point{Lon: 0, Lat: 0},
		End:    geospatial.Point{Lon: 1, Lat: 0},
		Length: 111000, // Approximate 1 degree in meters
	}

	// Test point directly above the line
	testPoint := geospatial.Point{Lon: 0.5, Lat: 0.5}
	snappedPoint, distance := geospatial.SnapPointToSegment(testPoint, segment)

	// Point should snap to (0.5, 0)
	assert.InDelta(t, snappedPoint.Lon, 0.5, 0.01, "Longitude should be approximately 0.5")
	assert.InDelta(t, snappedPoint.Lat, 0, 0.01, "Latitude should be approximately 0")
	assert.Greater(t, distance, 0.0, "Distance should be greater than 0")
}

// TestCalculateBearing tests the bearing calculation
func TestCalculateBearing(t *testing.T) {
	from := geospatial.Point{Lon: 0, Lat: 0}
	to := geospatial.Point{Lon: 1, Lat: 0}

	bearing := geospatial.CalculateBearing(from, to)

	// Bearing towards east should be approximately 90 degrees
	assert.InDelta(t, bearing, 90, 10, "Bearing towards east should be approximately 90 degrees")
}

// TestBearingDifference tests the angular difference calculation
func TestBearingDifference(t *testing.T) {
	tests := []struct {
		bearing1 float64
		bearing2 float64
		expected float64
		desc     string
	}{
		{0, 45, 45, "difference of 45 degrees"},
		{0, 350, 10, "wrapping difference (350-0)"},
		{180, 0, 180, "opposite bearings"},
		{90, 270, 180, "opposite bearings (different)"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			diff := geospatial.BearingDifference(tt.bearing1, tt.bearing2)
			assert.InDelta(t, diff, tt.expected, 1, "Bearing difference should be approximately %f", tt.expected)
		})
	}
}

// TestMapMatchingServiceWithMockRepository tests map matching service
func TestMapMatchingServiceWithMockRepository(t *testing.T) {
	mockRepo := new(MockRoutingRepository)

	// Mock the GetEdgesNear method to return test edges
	mockRepo.On("GetEdgesNear", mock.Anything, mock.Anything, mock.Anything).
		Return([]*domain.RoutingEdge{
			{
				ID:           1,
				LengthMeters: 1000,
				Geometry:     []byte{},
			},
		}, nil)

	service := NewMapMatchingService(mockRepo)

	// Test with insufficient points
	config := geospatial.MapMatchingConfig{MaxSearchRadius: 50, MinPoints: 2}
	result, err := service.MatchActivityGeometry([]geospatial.Point{}, config)

	assert.Error(t, err, "Should return error for insufficient points")
	assert.Nil(t, result, "Result should be nil for insufficient points")

	// Test with valid points
	points := []geospatial.Point{
		{Lon: 0, Lat: 0},
		{Lon: 0.001, Lat: 0.001},
	}

	result, err = service.MatchActivityGeometry(points, config)
	assert.NoError(t, err, "Should not return error for valid points")
	assert.NotNil(t, result, "Result should not be nil")
	assert.GreaterOrEqual(t, len(result.MatchedPoints), 2, "Should have at least 2 matched points")
}

// TestValidateMatchingQuality tests quality validation
func TestValidateMatchingQuality(t *testing.T) {
	tests := []struct {
		result      *geospatial.MapMatchResult
		shouldError bool
		description string
	}{
		{
			&geospatial.MapMatchResult{
				SuccessCount: 0,
				FailureCount: 10,
				AverageError: 50,
			},
			true,
			"no successful matches",
		},
		{
			&geospatial.MapMatchResult{
				SuccessCount: 3,
				FailureCount: 7,
				AverageError: 30,
			},
			false,
			"50% success rate with low error",
		},
		{
			&geospatial.MapMatchResult{
				SuccessCount: 8,
				FailureCount: 2,
				AverageError: 150,
			},
			true,
			"high success rate but excessive error",
		},
		{
			&geospatial.MapMatchResult{
				SuccessCount: 4,
				FailureCount: 6,
				AverageError: 25,
			},
			false,
			"minimum valid quality",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := tt.result.ValidateQuality()
			if tt.shouldError {
				assert.Error(t, err, "Should return error")
			} else {
				assert.NoError(t, err, "Should not return error")
			}
		})
	}
}

// TestGetHotEdges tests retrieval of hot edges
func TestGetHotEdges(t *testing.T) {
	mockRepo := new(MockRoutingRepository)

	expectedEdges := []*domain.RoutingEdge{
		{ID: 1, PopularityScore: 100, LengthMeters: 1000},
		{ID: 2, PopularityScore: 80, LengthMeters: 800},
	}

	mockRepo.On("GetHotEdges", 10, 0).Return(expectedEdges, nil)

	service := NewMapMatchingService(mockRepo)
	edges, err := service.GetHotEdges(10, 0)

	assert.NoError(t, err, "Should not return error")
	assert.Equal(t, len(edges), 2, "Should return 2 edges")
	assert.Equal(t, edges[0].ID, int64(1), "First edge should have ID 1")
	assert.Equal(t, edges[0].PopularityScore, 100, "First edge should have popularity 100")
}

// TestGetHeatmapData tests heatmap data retrieval
func TestGetHeatmapData(t *testing.T) {
	mockRepo := new(MockRoutingRepository)

	expectedTiles := []*domain.HeatmapTile{
		{Z: 12, X: 100, Y: 100, AveragePopularity: 50.5, MaxPopularity: 100, EdgeCount: 10},
		{Z: 12, X: 101, Y: 100, AveragePopularity: 30.2, MaxPopularity: 60, EdgeCount: 8},
	}

	mockRepo.On("GetHeatmapTiles", -180.0, -85.0, 180.0, 85.0, 12).Return(expectedTiles, nil)

	service := NewMapMatchingService(mockRepo)
	tiles, err := service.GetHeatmapData(-180, -85, 180, 85, 12)

	assert.NoError(t, err, "Should not return error")
	assert.Equal(t, len(tiles), 2, "Should return 2 tiles")
	assert.Equal(t, tiles[0].MaxPopularity, 100, "First tile max popularity should be 100")
}

// TestInvalidZoomLevel tests zoom level validation
func TestInvalidZoomLevel(t *testing.T) {
	mockRepo := new(MockRoutingRepository)
	service := NewMapMatchingService(mockRepo)

	_, err := service.GetHeatmapData(-180, -85, 180, 85, 30)
	assert.Error(t, err, "Should return error for invalid zoom level")
}
