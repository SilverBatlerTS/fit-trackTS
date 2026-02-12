package domain

import (
	"time"

	"github.com/google/uuid"
)

// SportType represents the type of sport activity
type SportType string

const (
	SportTypeRoadBike SportType = "road_bike"
	SportTypeMTB      SportType = "mtb"
	SportTypeRunning  SportType = "running"
	SportTypeHiking   SportType = "hiking"
	SportTypeOther    SportType = "other"
)

// ProcessingStatus represents the status of activity processing
type ProcessingStatus string

const (
	ProcessingStatusPending    ProcessingStatus = "pending"
	ProcessingStatusProcessing ProcessingStatus = "processing"
	ProcessingStatusCompleted  ProcessingStatus = "completed"
	ProcessingStatusFailed     ProcessingStatus = "failed"
)

// Activity represents an activity entity in the domain
type Activity struct {
	ID                  uuid.UUID        `json:"id"`
	UserID              uuid.UUID        `json:"user_id"`
	Name                string           `json:"name,omitempty"`
	SportType           SportType        `json:"sport_type"`
	ActivityDate        time.Time        `json:"activity_date"`
	Geometry            []byte           `json:"-"` // PostGIS geometry (WKB format)
	DistanceMeters      float64          `json:"distance_meters"`
	ElevationGainMeters float64          `json:"elevation_gain_meters"`
	ElevationLossMeters float64          `json:"elevation_loss_meters"`
	DurationSeconds     int              `json:"duration_seconds"`
	AvgHeartRate        *int             `json:"avg_heart_rate,omitempty"`
	MaxHeartRate        *int             `json:"max_heart_rate,omitempty"`
	AvgWatts            *int             `json:"avg_watts,omitempty"`
	MaxWatts            *int             `json:"max_watts,omitempty"`
	AvgSpeedKmh         *float64         `json:"avg_speed_kmh,omitempty"`
	MaxSpeedKmh         *float64         `json:"max_speed_kmh,omitempty"`
	FileType            string           `json:"file_type"`
	FilePath            string           `json:"file_path,omitempty"`
	ProcessingStatus    ProcessingStatus `json:"processing_status"`
	ErrorMessage        string           `json:"error_message,omitempty"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`
}

// ActivityRepository defines the interface for activity data access
type ActivityRepository interface {
	Create(activity *Activity) error
	GetByID(id uuid.UUID) (*Activity, error)
	GetByIDAndUserID(id uuid.UUID, userID uuid.UUID) (*Activity, error)
	GetByUserID(userID uuid.UUID, limit, offset int) ([]*Activity, error)
	GetByUserIDAndSportType(userID uuid.UUID, sportType SportType, limit, offset int) ([]*Activity, error)
	Update(activity *Activity) error
	Delete(id uuid.UUID) error
	CountByUserID(userID uuid.UUID) (int, error)
}
