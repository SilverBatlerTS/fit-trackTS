package geospatial

import (
	"fmt"
	"math"
)

// MatchedPoint представляет точку, сопоставленную с ребром маршрута
type MatchedPoint struct {
	OriginalPoint Point
	MatchedPoint  Point
	EdgeID        int64
	Distance      float64 // Расстояние от исходной точки до сопоставленной точки (в метрах)
	IsSnapped     bool    // Истина, если точка успешно привязана (snapped)
}

// MapMatchingConfig содержит параметры алгоритма map matching
type MapMatchingConfig struct {
	MaxSearchRadius float64 // Максимальный радиус поиска в метрах (по умолчанию: 50)
	MinPoints       int     // Минимальное количество точек для корректного сопоставления (по умолчанию: 2)
}

// EdgeSegment представляет линейный сегмент ребра маршрута
type EdgeSegment struct {
	ID      int64
	Start   Point
	End     Point
	Length  float64
	Bearing float64
}

// SnapPointToSegment привязывает одну точку к сегменту линии
// Возвращает привязанную точку и расстояние от исходной точки
// Использует алгоритм перпендикулярной проекции
func SnapPointToSegment(point Point, segment EdgeSegment) (Point, float64) {
	const earthRadiusM = 6371000 // Earth radius in meters

	// Перевести в радианы
	lat1 := segment.Start.Lat * math.Pi / 180
	lon1 := segment.Start.Lon * math.Pi / 180
	lat2 := segment.End.Lat * math.Pi / 180
	lon2 := segment.End.Lon * math.Pi / 180
	lat := point.Lat * math.Pi / 180
	lon := point.Lon * math.Pi / 180

	// Вектор от начала сегмента до конца
	dLat := lat2 - lat1
	dLon := lon2 - lon1

	// Вектор от начала сегмента до точки
	pLat := lat - lat1
	pLon := lon - lon1

	// Вычислить параметр проекции (0 = начало, 1 = конец)
	// Используя скалярное произведение: t = (P · A) / |A|²
	dLat2 := dLat * dLat
	dLon2 := dLon * dLon
	denominator := dLat2 + dLon2

	if denominator == 0 {
		// Start and end are the same point
		return segment.Start, haversineDistance(point, segment.Start)
	}

	t := (pLat*dLat + pLon*dLon) / denominator

	// Ограничить t в диапазоне [0, 1], чтобы проекция была внутри сегмента
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}

	// Вычислить привязанную точку
	snappedLat := lat1 + t*dLat
	snappedLon := lon1 + t*dLon

	snappedPoint := Point{
		Lat: snappedLat * 180 / math.Pi,
		Lon: snappedLon * 180 / math.Pi,
	}

	distance := haversineDistance(point, snappedPoint)

	return snappedPoint, distance
}

// haversineDistance вычисляет расстояние между двумя точками в метрах
func haversineDistance(p1, p2 Point) float64 {
	const earthRadiusM = 6371000

	lat1 := p1.Lat * math.Pi / 180
	lat2 := p2.Lat * math.Pi / 180
	deltaLat := (p2.Lat - p1.Lat) * math.Pi / 180
	deltaLon := (p2.Lon - p1.Lon) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusM * c
}

// CalculateBearing вычисляет пеленг (азимут) между двумя точками в градусах [0, 360)
func CalculateBearing(from, to Point) float64 {
	lat1 := from.Lat * math.Pi / 180
	lat2 := to.Lat * math.Pi / 180
	dLon := (to.Lon - from.Lon) * math.Pi / 180

	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) -
		math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)

	bearing := math.Atan2(y, x) * 180 / math.Pi
	// Normalize to [0, 360)
	if bearing < 0 {
		bearing += 360
	}

	return bearing
}

// BearingDifference вычисляет минимальную разницу между двумя азимутами
// Возвращает значение в диапазоне [0, 180]
func BearingDifference(bearing1, bearing2 float64) float64 {
	diff := math.Abs(bearing1 - bearing2)
	if diff > 180 {
		diff = 360 - diff
	}
	return diff
}

// MapMatchResult представляет результат map matching для всей активности
type MapMatchResult struct {
	MatchedPoints   []MatchedPoint
	MatchedEdgeIDs  []int64
	SuccessCount    int
	FailureCount    int
	AverageError    float64
	MatchedSegments []MatchedSegment
}

// MatchedSegment представляет непрерывный сегмент сопоставленных точек, относящийся к одному ребру
type MatchedSegment struct {
	EdgeID        int64
	PointCount    int
	AverageError  float64
	SegmentPoints []MatchedPoint
}

// ValidateConfig проверяет конфигурацию и устанавливает значения по умолчанию при необходимости
func (cfg *MapMatchingConfig) Validate() {
	if cfg.MaxSearchRadius <= 0 {
		cfg.MaxSearchRadius = 50 // default 50 meters
	}
	if cfg.MinPoints <= 0 {
		cfg.MinPoints = 2
	}
}

// ValidateQuality проверяет, соответствует ли результат сопоставления требованиям качества
// Возвращает ошибку, если качество ниже допустимого
func (result *MapMatchResult) ValidateQuality() error {
	if result.SuccessCount == 0 {
		return fmt.Errorf("нет успешно сопоставленных точек")
	}

	successRate := float64(result.SuccessCount) / float64(result.SuccessCount+result.FailureCount)
	if successRate < 0.5 {
		return fmt.Errorf("низкий процент успешного сопоставления: %.1f%% (требуется минимум 50%%)", successRate*100)
	}
	if result.AverageError > 100 {
		return fmt.Errorf("средняя ошибка сопоставления слишком велика: %.1f метров (максимум 100м)", result.AverageError)
	}

	return nil
}

// CalculateSegmentLength вычисляет длину сегмента в метрах
func CalculateSegmentLength(points []Point) float64 {
	var totalLength float64
	for i := 1; i < len(points); i++ {
		totalLength += haversineDistance(points[i-1], points[i])
	}
	return totalLength
}
