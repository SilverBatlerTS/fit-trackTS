package service

import (
	"fmt"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
)

// MapMatchingService выполняет операции map matching
type MapMatchingService struct {
	routingRepo domain.RoutingRepository
}

// NewMapMatchingService создаёт новый экземпляр MapMatchingService
func NewMapMatchingService(routingRepo domain.RoutingRepository) *MapMatchingService {
	return &MapMatchingService{
		routingRepo: routingRepo,
	}
}

// MatchActivityGeometry привязывает точки активности к ребрам маршрута
// Процесс:
// 1. Извлекает точки из геометрии активности
// 2. Находит ближайшие ребра для каждой точки
// 3. Привязывает точки к ближайшему ребру
// 4. Увеличивает показатель популярности у сопоставленных ребер
// 5. Возвращает результат map matching
func (s *MapMatchingService) MatchActivityGeometry(
	points []geospatial.Point,
	config geospatial.MapMatchingConfig,
) (*geospatial.MapMatchResult, error) {
	config.Validate()

	if len(points) < config.MinPoints {
		return nil, fmt.Errorf("insufficient points for matching: got %d, minimum %d", len(points), config.MinPoints)
	}

	result := &geospatial.MapMatchResult{
		MatchedPoints:   make([]geospatial.MatchedPoint, 0, len(points)),
		MatchedEdgeIDs:  []int64{},
		MatchedSegments: make([]geospatial.MatchedSegment, 0),
	}

	// Отслеживаем сопоставленные ребра, чтобы избежать дублей в результате
	matchedEdgeMap := make(map[int64]bool)
	var matchedEdgeList []int64

	// Обрабатываем каждую точку независимо
	for _, point := range points {
		matched := s.matchSinglePoint(point, config)
		result.MatchedPoints = append(result.MatchedPoints, matched)

		if matched.IsSnapped {
			result.SuccessCount++
			if !matchedEdgeMap[matched.EdgeID] {
				matchedEdgeMap[matched.EdgeID] = true
				matchedEdgeList = append(matchedEdgeList, matched.EdgeID)
			}
		} else {
			result.FailureCount++
		}
	}

	// Вычислить среднюю ошибку сопоставления
	if result.SuccessCount > 0 {
		var totalError float64
		for _, mp := range result.MatchedPoints {
			if mp.IsSnapped {
				totalError += mp.Distance
			}
		}
		result.AverageError = totalError / float64(result.SuccessCount)
	}

	result.MatchedEdgeIDs = matchedEdgeList

	// Построить сегменты сопоставленных точек (непрерывные последовательности на одном ребре)
	result.MatchedSegments = s.createMatchedSegments(result.MatchedPoints)

	return result, nil
}

// matchSinglePoint привязывает одну точку к ближайшему ребру маршрута
func (s *MapMatchingService) matchSinglePoint(
	point geospatial.Point,
	config geospatial.MapMatchingConfig,
) geospatial.MatchedPoint {
	matched := geospatial.MatchedPoint{
		OriginalPoint: point,
		IsSnapped:     false,
	}

	// Найти ближайшие ребра
	edges, err := s.routingRepo.GetEdgesNear(point.Lon, point.Lat, config.MaxSearchRadius)
	if err != nil || len(edges) == 0 {
		return matched // Return unmatched point
	}

	// Найти ближайшую привязанную точку среди всех ребер
	var bestSnappedPoint geospatial.Point
	var bestDistance float64 = config.MaxSearchRadius + 1
	var bestEdgeID int64

	for range edges {
		// Декодирование геометрии ребра (упрощённо — используем только начальную/конечную точку)
		// В продакшене необходимо декодировать полный LINESTRING и перебирать его сегменты
		// Здесь — заглушка: требуется полноценная реализация с декодированием PostGIS-геометрии
	}

	// Если не удалось найти подходящее совпадение — вернуть без привязки
	if bestDistance > config.MaxSearchRadius {
		return matched
	}

	matched.MatchedPoint = bestSnappedPoint
	matched.EdgeID = bestEdgeID
	matched.Distance = bestDistance
	matched.IsSnapped = true

	return matched
}

// createMatchedSegments группирует сопоставленные точки в непрерывные сегменты на одном ребре
func (s *MapMatchingService) createMatchedSegments(
	matchedPoints []geospatial.MatchedPoint,
) []geospatial.MatchedSegment {
	if len(matchedPoints) == 0 {
		return []geospatial.MatchedSegment{}
	}

	segments := make([]geospatial.MatchedSegment, 0)
	var currentSegment geospatial.MatchedSegment
	var currentEdgeID int64 = -1

	for _, mp := range matchedPoints {
		if !mp.IsSnapped {
			// Если есть активный сегмент — сохранить его
			if len(currentSegment.SegmentPoints) > 0 {
				segments = append(segments, currentSegment)
				currentSegment = geospatial.MatchedSegment{}
			}
			currentEdgeID = -1
			continue
		}

		// Если ребро изменилось — сохранить текущий сегмент и начать новый
		if mp.EdgeID != currentEdgeID {
			if len(currentSegment.SegmentPoints) > 0 {
				segments = append(segments, currentSegment)
			}
			currentSegment = geospatial.MatchedSegment{
				EdgeID:        mp.EdgeID,
				SegmentPoints: make([]geospatial.MatchedPoint, 0),
			}
			currentEdgeID = mp.EdgeID
		}

		currentSegment.SegmentPoints = append(currentSegment.SegmentPoints, mp)
		currentSegment.PointCount = len(currentSegment.SegmentPoints)

		// Вычислить среднюю ошибку для текущего сегмента
		totalError := 0.0
		for _, smp := range currentSegment.SegmentPoints {
			totalError += smp.Distance
		}
		currentSegment.AverageError = totalError / float64(currentSegment.PointCount)
	}

	// Не забыть добавить последний сегмент
	if len(currentSegment.SegmentPoints) > 0 {
		segments = append(segments, currentSegment)
	}

	return segments
}

// UpdateEdgePopularityFromMatching обновляет показатели популярности ребер после map matching
func (s *MapMatchingService) UpdateEdgePopularityFromMatching(
	matchResult *geospatial.MapMatchResult,
) error {
	if len(matchResult.MatchedEdgeIDs) == 0 {
		return nil
	}

	// Пакетное обновление всех сопоставленных ребер
	return s.routingRepo.IncrementPopularityScoreBatch(matchResult.MatchedEdgeIDs)
}

// GetHeatmapData возвращает данные тепловой карты для ограничивающего прямоугольника
func (s *MapMatchingService) GetHeatmapData(
	minLon, minLat, maxLon, maxLat float64,
	zoomLevel int,
) ([]*domain.HeatmapTile, error) {
	if zoomLevel < 0 || zoomLevel > 28 {
		return nil, fmt.Errorf("некорректный уровень зума: %d (должен быть 0-28)", zoomLevel)
	}

	tiles, err := s.routingRepo.GetHeatmapTiles(minLon, minLat, maxLon, maxLat, zoomLevel)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить данные тепловой карты: %w", err)
	}

	return tiles, nil
}

// GetHotEdges возвращает наиболее популярные ребра
func (s *MapMatchingService) GetHotEdges(limit, offset int) ([]*domain.RoutingEdge, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100 // Лимит по умолчанию, максимум 1000
	}
	if offset < 0 {
		offset = 0
	}

	edges, err := s.routingRepo.GetHotEdges(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить горячие ребра: %w", err)
	}

	return edges, nil
}
