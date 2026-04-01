package parser

import (
	"fmt"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
	"github.com/google/uuid"
)

// ParsedActivity представляет результат парсинга файла активности
type ParsedActivity struct {
	SportType           domain.SportType
	ActivityDate        time.Time
	Points              []geospatial.Point
	Elevations          []float64
	DistanceMeters      float64
	DurationSeconds     int
	ElevationGainMeters float64
	ElevationLossMeters float64
	AvgHeartRate        *int
	MaxHeartRate        *int
	AvgWatts            *int
	MaxWatts            *int
	AvgSpeedKmh         *float64
	MaxSpeedKmh         *float64
}

// Parser интерфейс для различных форматов файлов
type Parser interface {
	Parse(fileData []byte) (*ParsedActivity, error)
}

// ParseActivity парсит файл активности в зависимости от типа файла
func ParseActivity(fileData []byte, fileType string) (*ParsedActivity, error) {
	var parser Parser

	switch fileType {
	case "fit":
		parser = &FITParser{}
	case "gpx":
		parser = &GPXParser{}
	case "tcx":
		parser = &TCXParser{}
	default:
		return nil, fmt.Errorf("unsupported file type: %s", fileType)
	}

	return parser.Parse(fileData)
}

// ConvertToActivity конвертирует ParsedActivity в domain.Activity
func ConvertToActivity(parsed *ParsedActivity, userID string, fileName string, fileType string) (*domain.Activity, error) {
	if parsed == nil {
		return nil, fmt.Errorf("parsed activity is nil")
	}

	// Геометрия будет построена в репозитории с помощью SQL ST_MakeLine
	// Пока сохраняем точки в структуре, которую репозиторий сможет использовать
	// Точки будут переданы отдельно, а репозиторий сконструирует геометрию
	geometry := []byte{} // Empty - will be constructed in SQL

	// Вычислить набор подъёмов/снижений по высотам
	elevationGain, elevationLoss := geospatial.CalculateElevationGainLoss(parsed.Elevations)

	// Вычислить дистанцию, если она не задана в parsed
	distance := parsed.DistanceMeters
	if distance == 0 && len(parsed.Points) > 1 {
		distance = geospatial.CalculateDistance(parsed.Points)
	}

	// Вычислить среднюю скорость, если не задана
	avgSpeed := parsed.AvgSpeedKmh
	if avgSpeed == nil && parsed.DurationSeconds > 0 && distance > 0 {
		speed := (distance / 1000.0) / (float64(parsed.DurationSeconds) / 3600.0)
		avgSpeed = &speed
	}

	now := time.Now()
	activity := &domain.Activity{
		ID:                  uuid.New(),
		UserID:              uuid.MustParse(userID),
		Name:                fileName,
		SportType:           parsed.SportType,
		ActivityDate:        parsed.ActivityDate,
		Geometry:            geometry,
		DistanceMeters:      distance,
		ElevationGainMeters: elevationGain,
		ElevationLossMeters: elevationLoss,
		DurationSeconds:     parsed.DurationSeconds,
		AvgHeartRate:        parsed.AvgHeartRate,
		MaxHeartRate:        parsed.MaxHeartRate,
		AvgWatts:            parsed.AvgWatts,
		MaxWatts:            parsed.MaxWatts,
		AvgSpeedKmh:         avgSpeed,
		MaxSpeedKmh:         parsed.MaxSpeedKmh,
		FileType:            fileType,
		ProcessingStatus:    domain.ProcessingStatusCompleted,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	return activity, nil
}
