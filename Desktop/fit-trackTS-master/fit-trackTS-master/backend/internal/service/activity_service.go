package service

import (
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
	"github.com/fittrack/api/pkg/parser"
	"github.com/google/uuid"
)

// ActivityService handles activity business logic
type ActivityService struct {
	activityRepo domain.ActivityRepository
	uploadDir    string
}

// NewActivityService creates a new activity service
func NewActivityService(activityRepo domain.ActivityRepository, uploadDir string) *ActivityService {
	return &ActivityService{
		activityRepo: activityRepo,
		uploadDir:    uploadDir,
	}
}

// UploadRequest represents an activity file upload request
type UploadRequest struct {
	UserID   uuid.UUID
	FileData []byte
	FileName string
	FileType string // "fit", "gpx", "tcx"
}

// UploadResponse represents the response after uploading an activity
type UploadResponse struct {
	ActivityID uuid.UUID               `json:"activity_id"`
	Status     domain.ProcessingStatus `json:"status"`
	Message    string                  `json:"message"`
}

// UploadActivity handles file upload and starts async processing
func (s *ActivityService) UploadActivity(req *UploadRequest) (*UploadResponse, error) {
	// Validate file type
	fileType := strings.ToLower(req.FileType)
	if fileType == "" {
		// Try to detect from file extension
		ext := strings.ToLower(filepath.Ext(req.FileName))
		fileType = strings.TrimPrefix(ext, ".")
	}

	if fileType != "fit" && fileType != "gpx" && fileType != "tcx" {
		return nil, fmt.Errorf("unsupported file type: %s (supported: fit, gpx, tcx)", fileType)
	}

	// Create activity record with pending status
	now := time.Now()
	activity := &domain.Activity{
		ID:               uuid.New(),
		UserID:           req.UserID,
		Name:             req.FileName,
		SportType:        domain.SportTypeOther,
		ActivityDate:     now,
		Geometry:         []byte{},
		FileType:         fileType,
		FilePath:         "", // Will be set after saving file
		ProcessingStatus: domain.ProcessingStatusPending,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	// Save activity with pending status
	if err := s.activityRepo.Create(activity); err != nil {
		return nil, fmt.Errorf("failed to create activity record: %w", err)
	}

	// Start async processing in goroutine
	go s.processActivityAsync(activity.ID, req.FileData, req.FileName, fileType)

	return &UploadResponse{
		ActivityID: activity.ID,
		Status:     domain.ProcessingStatusPending,
		Message:    "Activity uploaded, processing started",
	}, nil
}

// processActivityAsync processes activity file asynchronously
func (s *ActivityService) processActivityAsync(activityID uuid.UUID, fileData []byte, fileName, fileType string) {
	// Update status to processing
	activity, err := s.activityRepo.GetByID(activityID)
	if err != nil {
		log.Printf("Error getting activity %s: %v", activityID, err)
		return
	}

	activity.ProcessingStatus = domain.ProcessingStatusProcessing
	if err := s.activityRepo.Update(activity); err != nil {
		log.Printf("Error updating activity status to processing: %v", err)
		return
	}

	// Parse file
	parsed, err := parser.ParseActivity(fileData, fileType)
	if err != nil {
		log.Printf("Error parsing activity file: %v", err)
		activity.ProcessingStatus = domain.ProcessingStatusFailed
		activity.ErrorMessage = fmt.Sprintf("Parse error: %v", err)
		s.activityRepo.Update(activity)
		return
	}

	// Convert to activity domain model
	activityUpdate, err := parser.ConvertToActivity(parsed, activity.UserID.String(), fileName, fileType)
	if err != nil {
		log.Printf("Error converting parsed data: %v", err)
		activity.ProcessingStatus = domain.ProcessingStatusFailed
		activity.ErrorMessage = fmt.Sprintf("Conversion error: %v", err)
		s.activityRepo.Update(activity)
		return
	}

	// Update activity with parsed data
	activity.Name = activityUpdate.Name
	activity.SportType = activityUpdate.SportType
	activity.ActivityDate = activityUpdate.ActivityDate
	activity.DistanceMeters = activityUpdate.DistanceMeters
	activity.ElevationGainMeters = activityUpdate.ElevationGainMeters
	activity.ElevationLossMeters = activityUpdate.ElevationLossMeters
	activity.DurationSeconds = activityUpdate.DurationSeconds
	activity.AvgHeartRate = activityUpdate.AvgHeartRate
	activity.MaxHeartRate = activityUpdate.MaxHeartRate
	activity.AvgWatts = activityUpdate.AvgWatts
	activity.MaxWatts = activityUpdate.MaxWatts
	activity.AvgSpeedKmh = activityUpdate.AvgSpeedKmh
	activity.MaxSpeedKmh = activityUpdate.MaxSpeedKmh
	activity.ProcessingStatus = domain.ProcessingStatusCompleted
	activity.UpdatedAt = time.Now()

	// Create geometry from points using repository extension method
	// Prefer update-in-place with a single GeoJSON parameter (avoids 65535 parameter limit)
	if repoGeo, ok := s.activityRepo.(interface {
		UpdateWithPointsGeoJSON(*domain.Activity, []geospatial.Point) error
	}); ok {
		log.Printf("UpdateWithPointsGeoJSON will be called with %d points", len(parsed.Points))
		if err := repoGeo.UpdateWithPointsGeoJSON(activity, parsed.Points); err != nil {
			log.Printf("Error updating activity with geometry: %v", err)
			activity.Geometry = []byte{}
			activity.ProcessingStatus = domain.ProcessingStatusCompleted
			activity.ErrorMessage = "Geometry update failed, but activity saved"
			_ = s.activityRepo.Update(activity)
		}
		log.Printf("Activity %s processed successfully", activityID)
		return
	}

	// Fallback: old approach (may hit parameter limit on large tracks)
	if repoExt, ok := s.activityRepo.(interface {
		CreateWithPointsV2(*domain.Activity, []geospatial.Point) error
	}); ok {
		log.Printf("CreateWithPointsV2 will be called with %d points", len(parsed.Points))
		// Delete old record and create new one with geometry
		_ = s.activityRepo.Delete(activityID)
		if err := repoExt.CreateWithPointsV2(activity, parsed.Points); err != nil {
			log.Printf("Error creating activity with geometry: %v", err)
			activity.Geometry = []byte{}
			activity.ProcessingStatus = domain.ProcessingStatusCompleted
			activity.ErrorMessage = "Geometry creation failed, but activity saved"
			_ = s.activityRepo.Create(activity)
		}
	} else {
		// Fallback: save without geometry
		activity.Geometry = []byte{}
		if err := s.activityRepo.Update(activity); err != nil {
			log.Printf("Error updating activity: %v", err)
		}
	}

	log.Printf("Activity %s processed successfully", activityID)
}

// GetActivities retrieves activities for a user with pagination
func (s *ActivityService) GetActivities(userID uuid.UUID, limit, offset int, sportType *domain.SportType) ([]*domain.Activity, int, error) {
	var activities []*domain.Activity
	var err error

	if sportType != nil {
		activities, err = s.activityRepo.GetByUserIDAndSportType(userID, *sportType, limit, offset)
	} else {
		activities, err = s.activityRepo.GetByUserID(userID, limit, offset)
	}

	if err != nil {
		return nil, 0, fmt.Errorf("failed to get activities: %w", err)
	}

	total, err := s.activityRepo.CountByUserID(userID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count activities: %w", err)
	}

	return activities, total, nil
}

// GetActivity retrieves a single activity by ID (internal use, no user check)
func (s *ActivityService) GetActivity(activityID uuid.UUID) (*domain.Activity, error) {
	activity, err := s.activityRepo.GetByID(activityID)
	if err != nil {
		return nil, fmt.Errorf("failed to get activity: %w", err)
	}
	return activity, nil
}

// GetActivityForUser retrieves a single activity by ID only if it belongs to the user (authorization)
func (s *ActivityService) GetActivityForUser(activityID uuid.UUID, userID uuid.UUID) (*domain.Activity, error) {
	activity, err := s.activityRepo.GetByIDAndUserID(activityID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get activity: %w", err)
	}
	return activity, nil
}

func (s *ActivityService) GetActivityGeometryGeoJSON(activityID uuid.UUID, userID uuid.UUID) (interface{}, error) {
	// Prefer repository-level GeoJSON conversion to avoid WKB decoding in the service.
	if repoExt, ok := s.activityRepo.(interface {
		GetGeometryGeoJSONByIDAndUserID(uuid.UUID, uuid.UUID) ([]byte, error)
	}); ok {
		b, err := repoExt.GetGeometryGeoJSONByIDAndUserID(activityID, userID)
		if err != nil {
			return nil, err
		}

		var v interface{}
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, fmt.Errorf("failed to parse geometry geojson: %w", err)
		}
		return v, nil
	}

	return nil, fmt.Errorf("geometry endpoint not supported by repository")
}
