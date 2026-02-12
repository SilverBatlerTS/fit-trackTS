package service

import (
	"fmt"
	"log"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
	"github.com/fittrack/api/pkg/parser"
	"github.com/google/uuid"
)

// ActivityServiceWithMapMatching расширяет ActivityService с поддержкой map matching
type ActivityServiceWithMapMatching struct {
	*ActivityService
	mapMatchingService *MapMatchingService
}

// NewActivityServiceWithMapMatching создаёт ActivityService с map matching
func NewActivityServiceWithMapMatching(
	activityService *ActivityService,
	mapMatchingService *MapMatchingService,
) *ActivityServiceWithMapMatching {
	return &ActivityServiceWithMapMatching{
		ActivityService:    activityService,
		mapMatchingService: mapMatchingService,
	}
}

// ProcessActivityWithMapMatching обрабатывает активность и выполняет map matching
// Процесс:
// 1. Парсит файл активности
// 2. Извлекает геометрию и метрики
// 3. Выполняет map matching (привязку к дорогам)
// 4. Сохраняет активность с результатами сопоставления
// 5. Обновляет популярность дорог
func (s *ActivityServiceWithMapMatching) ProcessActivityWithMapMatching(
	activityID uuid.UUID,
	activity *domain.Activity,
	parsed *parser.ParsedActivity,
) error {
	log.Printf("Starting map matching for activity %s", activityID)

	// Step 1: Validate points
	if len(parsed.Points) < 2 {
		log.Printf("Insufficient points for map matching: %d", len(parsed.Points))
		activity.ProcessingStatus = domain.ProcessingStatusFailed
		activity.ErrorMessage = "Insufficient points for map matching"
		return s.ActivityService.activityRepo.Update(activity)
	}

	// Step 2: Perform map matching with default config
	config := geospatial.MapMatchingConfig{
		MaxSearchRadius: 50.0, // 50 meters
		MinPoints:       2,
	}

	log.Printf("Matching %d points to routing network...", len(parsed.Points))
	matchResult, err := s.mapMatchingService.MatchActivityGeometry(parsed.Points, config)
	if err != nil {
		log.Printf("Map matching error: %v", err)
		activity.ProcessingStatus = domain.ProcessingStatusFailed
		activity.ErrorMessage = fmt.Sprintf("Map matching error: %v", err)
		return s.ActivityService.activityRepo.Update(activity)
	}

	// Step 3: Validate matching quality
	if !s.validateMatchingQuality(matchResult) {
		log.Printf(
			"Map matching quality validation failed: success_rate=%.2f%%, avg_error=%.2fm",
			float64(matchResult.SuccessCount)/float64(len(parsed.Points))*100,
			matchResult.AverageError,
		)
		// Don't fail, but log warning
		activity.ErrorMessage = fmt.Sprintf(
			"Low matching quality: %.1f%% success, %.1fm error",
			float64(matchResult.SuccessCount)/float64(len(parsed.Points))*100,
			matchResult.AverageError,
		)
	}

	// Step 4: Log matched result
	log.Printf("Matched to %d unique edges", len(matchResult.MatchedEdgeIDs))

	// Step 5: Save activity to database
	if repoExt, ok := s.activityRepo.(interface {
		CreateWithPointsV2(*domain.Activity, []geospatial.Point) error
	}); ok {
		if err := s.activityRepo.Delete(activityID); err != nil {
			log.Printf("Error deleting old activity: %v", err)
		}
		if err := repoExt.CreateWithPointsV2(activity, parsed.Points); err != nil {
			log.Printf("Error creating activity with geometry: %v", err)
			activity.ProcessingStatus = domain.ProcessingStatusFailed
			activity.ErrorMessage = "Failed to create geometry"
			s.activityRepo.Create(activity)
			return err
		}
	} else {
		if err := s.activityRepo.Update(activity); err != nil {
			log.Printf("Error updating activity: %v", err)
			return err
		}
	}

	// Step 6: Update edge popularity scores
	if len(matchResult.MatchedEdgeIDs) > 0 {
		log.Printf("Updating popularity scores for %d edges", len(matchResult.MatchedEdgeIDs))
		if err := s.mapMatchingService.UpdateEdgePopularityFromMatching(matchResult); err != nil {
			log.Printf("Warning: Failed to update edge popularity: %v", err)
			// Don't fail the entire process, but log the error
		}
	}

	log.Printf("Map matching completed successfully for activity %s", activityID)
	return nil
}

// validateMatchingQuality проверяет качество сопоставления
// Требования:
// - Minimum 50% успешных сопоставлений
// - Average error < 100 meters
func (s *ActivityServiceWithMapMatching) validateMatchingQuality(
	result *geospatial.MapMatchResult,
) bool {
	if len(result.MatchedPoints) == 0 {
		return false
	}

	successRate := float64(result.SuccessCount) / float64(len(result.MatchedPoints))
	if successRate < 0.5 {
		return false
	}

	if result.AverageError > 100.0 {
		return false
	}

	return true
}
