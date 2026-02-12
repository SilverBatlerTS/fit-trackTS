package service

import (
	"testing"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/internal/repository"
	"github.com/fittrack/api/pkg/parser"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockActivityRepository is a mock implementation for testing
type MockActivityRepository struct {
	mock.Mock
	activities map[uuid.UUID]*domain.Activity
}

func NewMockActivityRepository() *MockActivityRepository {
	return &MockActivityRepository{
		activities: make(map[uuid.UUID]*domain.Activity),
	}
}

func (m *MockActivityRepository) Create(activity *domain.Activity) error {
	m.Called(activity)
	m.activities[activity.ID] = activity
	return nil
}

func (m *MockActivityRepository) Update(activity *domain.Activity) error {
	m.Called(activity)
	m.activities[activity.ID] = activity
	return nil
}

func (m *MockActivityRepository) Delete(id uuid.UUID) error {
	m.Called(id)
	delete(m.activities, id)
	return nil
}

func (m *MockActivityRepository) GetByID(id uuid.UUID) (*domain.Activity, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Activity), args.Error(1)
}

func (m *MockActivityRepository) GetByIDAndUserID(activityID, userID uuid.UUID) (*domain.Activity, error) {
	args := m.Called(activityID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Activity), args.Error(1)
}

func (m *MockActivityRepository) GetByUserID(userID uuid.UUID, limit, offset int) ([]*domain.Activity, error) {
	args := m.Called(userID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Activity), args.Error(1)
}

func (m *MockActivityRepository) GetByUserIDAndSportType(userID uuid.UUID, sportType domain.SportType, limit, offset int) ([]*domain.Activity, error) {
	args := m.Called(userID, sportType, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Activity), args.Error(1)
}

func (m *MockActivityRepository) CountByUserID(userID uuid.UUID) (int, error) {
	args := m.Called(userID)
	return args.Int(0), args.Error(1)
}

// TestActivityService_UploadGPX tests GPX file upload
func TestActivityService_UploadGPX(t *testing.T) {
	// Sample valid GPX data
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <ele>35</ele>
        <time>2024-01-01T10:00:00Z</time>
      </trkpt>
      <trkpt lat="52.5201" lon="13.4051">
        <ele>36</ele>
        <time>2024-01-01T10:05:00Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	mockRepo := NewMockActivityRepository()
	mockRepo.On("Create", mock.MatchedBy(func(a *domain.Activity) bool {
		return a.ProcessingStatus == domain.ProcessingStatusPending
	})).Return(nil)
	mockRepo.On("GetByID", mock.Anything).Return(&domain.Activity{
		ID:               uuid.New(),
		ProcessingStatus: domain.ProcessingStatusPending,
	}, nil)
	mockRepo.On("Update", mock.Anything).Return(nil)

	service := NewActivityService(mockRepo, "./uploads")
	userID := uuid.New()

	req := &UploadRequest{
		UserID:   userID,
		FileData: []byte(gpxData),
		FileName: "test_activity.gpx",
		FileType: "gpx",
	}

	resp, err := service.UploadActivity(req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, domain.ProcessingStatusPending, resp.Status)
	mockRepo.AssertCalled(t, "Create", mock.Anything)
}

// TestActivityService_UploadTCX tests TCX file upload
func TestActivityService_UploadTCX(t *testing.T) {
	// Sample valid TCX data
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2024-01-01T10:00:00Z</Id>
      <Lap StartTime="2024-01-01T10:00:00Z">
        <TotalTimeSeconds>300</TotalTimeSeconds>
        <DistanceMeters>2000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Time>2024-01-01T10:00:00Z</Time>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
          <Trackpoint>
            <Time>2024-01-01T10:05:00Z</Time>
            <Position>
              <LatitudeDegrees>52.5210</LatitudeDegrees>
              <LongitudeDegrees>13.4060</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	mockRepo := NewMockActivityRepository()
	mockRepo.On("Create", mock.MatchedBy(func(a *domain.Activity) bool {
		return a.ProcessingStatus == domain.ProcessingStatusPending
	})).Return(nil)
	mockRepo.On("GetByID", mock.Anything).Return(&domain.Activity{
		ID:               uuid.New(),
		ProcessingStatus: domain.ProcessingStatusPending,
	}, nil)
	mockRepo.On("Update", mock.Anything).Return(nil)

	service := NewActivityService(mockRepo, "./uploads")
	userID := uuid.New()

	req := &UploadRequest{
		UserID:   userID,
		FileData: []byte(tcxData),
		FileName: "test_activity.tcx",
		FileType: "tcx",
	}

	resp, err := service.UploadActivity(req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, domain.ProcessingStatusPending, resp.Status)
	mockRepo.AssertCalled(t, "Create", mock.Anything)
}

// TestActivityService_UploadInvalidFormat tests unsupported file format
func TestActivityService_UploadInvalidFormat(t *testing.T) {
	mockRepo := NewMockActivityRepository()
	service := NewActivityService(mockRepo, "./uploads")
	userID := uuid.New()

	req := &UploadRequest{
		UserID:   userID,
		FileData: []byte("some data"),
		FileName: "test_activity.xyz",
		FileType: "xyz",
	}

	resp, err := service.UploadActivity(req)

	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "unsupported")
}

// TestActivityService_GetActivities tests retrieving user activities
func TestActivityService_GetActivities(t *testing.T) {
	userID := uuid.New()
	activity1 := &domain.Activity{
		ID:        uuid.New(),
		UserID:    userID,
		SportType: domain.SportTypeRoadBike,
	}
	activity2 := &domain.Activity{
		ID:        uuid.New(),
		UserID:    userID,
		SportType: domain.SportTypeRunning,
	}

	mockRepo := NewMockActivityRepository()
	mockRepo.On("GetByUserID", userID, 20, 0).Return([]*domain.Activity{activity1, activity2}, nil)
	mockRepo.On("CountByUserID", userID).Return(2, nil)

	service := NewActivityService(mockRepo, "./uploads")
	activities, total, err := service.GetActivities(userID, 20, 0, nil)

	require.NoError(t, err)
	assert.Equal(t, 2, total)
	assert.Equal(t, 2, len(activities))
	mockRepo.AssertCalled(t, "GetByUserID", userID, 20, 0)
	mockRepo.AssertCalled(t, "CountByUserID", userID)
}

// TestActivityService_GetActivitiesBySportType tests filtering by sport type
func TestActivityService_GetActivitiesBySportType(t *testing.T) {
	userID := uuid.New()
	sportType := domain.SportTypeRoadBike
	activity := &domain.Activity{
		ID:        uuid.New(),
		UserID:    userID,
		SportType: sportType,
	}

	mockRepo := NewMockActivityRepository()
	mockRepo.On("GetByUserIDAndSportType", userID, sportType, 20, 0).Return([]*domain.Activity{activity}, nil)
	mockRepo.On("CountByUserID", userID).Return(1, nil)

	service := NewActivityService(mockRepo, "./uploads")
	activities, total, err := service.GetActivities(userID, 20, 0, &sportType)

	require.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Equal(t, 1, len(activities))
	assert.Equal(t, sportType, activities[0].SportType)
}

// TestActivityService_GetActivityForUser tests authorization check
func TestActivityService_GetActivityForUser(t *testing.T) {
	userID := uuid.New()
	otherUserID := uuid.New()
	activityID := uuid.New()
	activity := &domain.Activity{
		ID:     activityID,
		UserID: userID,
	}

	mockRepo := NewMockActivityRepository()
	mockRepo.On("GetByIDAndUserID", activityID, userID).Return(activity, nil)
	mockRepo.On("GetByIDAndUserID", activityID, otherUserID).Return(nil, repository.ErrActivityNotFound)

	service := NewActivityService(mockRepo, "./uploads")

	// Same user - should work
	result, err := service.GetActivityForUser(activityID, userID)
	require.NoError(t, err)
	assert.Equal(t, activity, result)

	// Different user - should fail
	result, err = service.GetActivityForUser(activityID, otherUserID)
	assert.Error(t, err)
	assert.Nil(t, result)
}

// BenchmarkParseGPX benchmarks GPX parsing
func BenchmarkParseGPX(b *testing.B) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050"><ele>35</ele><time>2024-01-01T10:00:00Z</time></trkpt>
      <trkpt lat="52.5201" lon="13.4051"><ele>36</ele><time>2024-01-01T10:05:00Z</time></trkpt>
    </trkseg>
  </trk>
</gpx>`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser.ParseActivity([]byte(gpxData), "gpx")
	}
}
