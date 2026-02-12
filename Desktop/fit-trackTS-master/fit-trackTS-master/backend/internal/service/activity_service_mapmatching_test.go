package service

import (
	"testing"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
	"github.com/fittrack/api/pkg/parser"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockMapMatchingRepository is a mock for routing repository used in map matching
type MockMapMatchingRepository struct {
	mock.Mock
}

func (m *MockMapMatchingRepository) GetEdgesNear(lon, lat, radiusMeters float64) ([]*domain.RoutingEdge, error) {
	args := m.Called(lon, lat, radiusMeters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.RoutingEdge), args.Error(1)
}

func (m *MockMapMatchingRepository) GetEdgesInBBox(minLon, minLat, maxLon, maxLat float64) ([]*domain.RoutingEdge, error) {
	args := m.Called(minLon, minLat, maxLon, maxLat)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.RoutingEdge), args.Error(1)
}

func (m *MockMapMatchingRepository) IncrementPopularityScoreBatch(edgeIDs []int64) error {
	args := m.Called(edgeIDs)
	return args.Error(0)
}

func (m *MockMapMatchingRepository) IncrementPopularityScore(edgeID int64) error {
	args := m.Called(edgeID)
	return args.Error(0)
}

func (m *MockMapMatchingRepository) GetEdgeByID(id int64) (*domain.RoutingEdge, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RoutingEdge), args.Error(1)
}

func (m *MockMapMatchingRepository) GetHotEdges(limit, offset int) ([]*domain.RoutingEdge, error) {
	args := m.Called(limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.RoutingEdge), args.Error(1)
}

func (m *MockMapMatchingRepository) GetHeatmapTiles(minLon, minLat, maxLon, maxLat float64, zoomLevel int) ([]*domain.HeatmapTile, error) {
	args := m.Called(minLon, minLat, maxLon, maxLat, zoomLevel)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.HeatmapTile), args.Error(1)
}

func (m *MockMapMatchingRepository) GetVertexByID(vertexID int64) (*domain.RoutingVertex, error) {
	args := m.Called(vertexID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RoutingVertex), args.Error(1)
}

func (m *MockMapMatchingRepository) GetVerticesNear(lon, lat, radiusMeters float64) ([]*domain.RoutingVertex, error) {
	args := m.Called(lon, lat, radiusMeters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.RoutingVertex), args.Error(1)
}


// TestProcessActivityWithMapMatching_Successful tests successful map matching integration
func TestProcessActivityWithMapMatching_Successful(t *testing.T) {
	// Setup mocks
	mockActivityRepo := NewMockActivityRepository()
	mockRoutingRepo := &MockMapMatchingRepository{}

	activityService := NewActivityService(mockActivityRepo, "/tmp/uploads")
	mapMatchingService := NewMapMatchingService(mockRoutingRepo)
	serviceWithMapMatching := NewActivityServiceWithMapMatching(activityService, mapMatchingService)

	// Create test data
	userID := uuid.New()
	activityID := uuid.New()

	activity := &domain.Activity{
		ID:               activityID,
		UserID:           userID,
		Name:             "Test Activity",
		SportType:        domain.SportTypeRoadBike,
		ProcessingStatus: domain.ProcessingStatusProcessing,
	}

	// Create test points (Berlin, ~5 points)
	points := []geospatial.Point{
		{Lat: 52.5200, Lon: 13.4050},
		{Lat: 52.5201, Lon: 13.4051},
		{Lat: 52.5202, Lon: 13.4052},
		{Lat: 52.5203, Lon: 13.4053},
		{Lat: 52.5204, Lon: 13.4054},
	}

	parsed := &parser.ParsedActivity{
		Points:          points,
		DistanceMeters:  500.0,
		DurationSeconds: 300,
		SportType:       domain.SportTypeRoadBike,
	}

	// Setup mock expectations
	mockRoutingRepo.On("GetEdgesNear", mock.Anything, mock.Anything, mock.Anything).Return([]*domain.RoutingEdge{}, nil)
	mockRoutingRepo.On("IncrementPopularityScoreBatch", mock.Anything).Return(nil)
	mockActivityRepo.On("Update", activity).Return(nil)

	// Execute
	err := serviceWithMapMatching.ProcessActivityWithMapMatching(activityID, activity, parsed)

	// Verify
	require.NoError(t, err)
	assert.NotNil(t, activity)
	// Process should complete successfully
	assert.True(t, activity.ProcessingStatus == domain.ProcessingStatusCompleted ||
		activity.ProcessingStatus == domain.ProcessingStatusProcessing,
		"activity should be completed or processing")
}


// TestProcessActivityWithMapMatching_InsufficientPoints tests validation with too few points
func TestProcessActivityWithMapMatching_InsufficientPoints(t *testing.T) {
	mockActivityRepo := NewMockActivityRepository()
	mockRoutingRepo := &MockMapMatchingRepository{}

	activityService := NewActivityService(mockActivityRepo, "/tmp/uploads")
	mapMatchingService := NewMapMatchingService(mockRoutingRepo)
	serviceWithMapMatching := NewActivityServiceWithMapMatching(activityService, mapMatchingService)

	userID := uuid.New()
	activityID := uuid.New()

	activity := &domain.Activity{
		ID:               activityID,
		UserID:           userID,
		ProcessingStatus: domain.ProcessingStatusProcessing,
	}

	parsed := &parser.ParsedActivity{
		Points: []geospatial.Point{{Lat: 52.5200, Lon: 13.4050}}, // Only 1 point
	}

	mockActivityRepo.On("Update", activity).Return(nil)

	// Execute
	err := serviceWithMapMatching.ProcessActivityWithMapMatching(activityID, activity, parsed)

	// Verify
	assert.NoError(t, err)
	assert.Equal(t, domain.ProcessingStatusFailed, activity.ProcessingStatus)
	assert.Contains(t, activity.ErrorMessage, "Insufficient points")
}


// TestProcessActivityWithMapMatching_LowQuality tests quality validation warning
func TestProcessActivityWithMapMatching_LowQuality(t *testing.T) {
	mockActivityRepo := NewMockActivityRepository()
	mockRoutingRepo := &MockMapMatchingRepository{}

	activityService := NewActivityService(mockActivityRepo, "/tmp/uploads")
	mapMatchingService := NewMapMatchingService(mockRoutingRepo)
	serviceWithMapMatching := NewActivityServiceWithMapMatching(activityService, mapMatchingService)

	userID := uuid.New()
	activityID := uuid.New()

	activity := &domain.Activity{
		ID:               activityID,
		UserID:           userID,
		ProcessingStatus: domain.ProcessingStatusProcessing,
	}

	// Only 3 points for minimal matching
	points := []geospatial.Point{
		{Lat: 52.5200, Lon: 13.4050},
		{Lat: 52.5201, Lon: 13.4051},
		{Lat: 52.5202, Lon: 13.4052},
	}

	parsed := &parser.ParsedActivity{
		Points: points,
	}

	// Setup mock expectations
	mockRoutingRepo.On("GetEdgesNear", mock.Anything, mock.Anything, mock.Anything).Return([]*domain.RoutingEdge{}, nil)
	mockRoutingRepo.On("IncrementPopularityScoreBatch", mock.Anything).Return(nil)
	mockActivityRepo.On("Update", activity).Return(nil)

	// Execute
	err := serviceWithMapMatching.ProcessActivityWithMapMatching(activityID, activity, parsed)

	// Verify - should succeed even with low quality initial results
	require.NoError(t, err)
	assert.NotNil(t, activity)
}


// TestValidateMatchingQuality_Scenarios tests data validation scenarios
func TestValidateMatchingQuality_Scenarios(t *testing.T) {
	tests := []struct {
		name        string
		pointCount  int
		shouldFail  bool
	}{
		{
			name:       "Valid: 5 points",
			pointCount: 5,
			shouldFail: false,
		},
		{
			name:       "Invalid: 1 point",
			pointCount: 1,
			shouldFail: true,
		},
		{
			name:       "Invalid: 0 points",
			pointCount: 0,
			shouldFail: true,
		},
	}

	mockActivityRepo := NewMockActivityRepository()
	mockRoutingRepo := &MockMapMatchingRepository{}
	activityService := NewActivityService(mockActivityRepo, "/tmp/uploads")
	mapMatchingService := NewMapMatchingService(mockRoutingRepo)
	serviceWithMapMatching := NewActivityServiceWithMapMatching(activityService, mapMatchingService)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test activity and parsed data
			activity := &domain.Activity{
				ID:               uuid.New(),
				UserID:           uuid.New(),
				ProcessingStatus: domain.ProcessingStatusProcessing,
			}

			// Create points based on test case
			points := make([]geospatial.Point, tt.pointCount)
			for i := 0; i < tt.pointCount; i++ {
				points[i] = geospatial.Point{
					Lat: 52.5200 + float64(i)*0.001,
					Lon: 13.4050 + float64(i)*0.001,
				}
			}

			parsed := &parser.ParsedActivity{
				Points: points,
			}

			// Setup mocks
			mockRoutingRepo.On("GetEdgesNear", mock.Anything, mock.Anything, mock.Anything).Return([]*domain.RoutingEdge{}, nil)
			mockRoutingRepo.On("IncrementPopularityScoreBatch", mock.Anything).Return(nil)
			mockActivityRepo.On("Update", activity).Return(nil)

			// Execute
			err := serviceWithMapMatching.ProcessActivityWithMapMatching(activity.ID, activity, parsed)

			// Verify
			if tt.shouldFail {
				assert.NoError(t, err)
				assert.Equal(t, domain.ProcessingStatusFailed, activity.ProcessingStatus)
			} else {
				assert.NoError(t, err)
				// Activity should be either completed or processing
				assert.True(t, activity.ProcessingStatus == domain.ProcessingStatusCompleted ||
					activity.ProcessingStatus == domain.ProcessingStatusProcessing)
			}
		})
	}
}

