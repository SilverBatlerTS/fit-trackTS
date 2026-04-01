package geospatial

import (
	"math"
)

// earthRadiusM радиус Земли в метрах (WGS84)
const earthRadiusM = 6371000.0

// Point представляет географическую точку (lon, lat) в системе координат WGS84
type Point struct {
	Lon float64
	Lat float64
}

// IsValid проверяет, что координаты точки находятся в допустимых пределах
// Долгота: [-180, 180], Широта: [-90, 90]
func (p Point) IsValid() bool {
	return p.Lon >= -180 && p.Lon <= 180 && p.Lat >= -90 && p.Lat <= 90
}

// CalculateElevationGainLoss вычисляет суммарный набор подъёмов и снижений по массиву высот
// elevations: срез значений высот в метрах
// Возвращает: gain (метры), loss (метры)
func CalculateElevationGainLoss(elevations []float64) (gain, loss float64) {
	if len(elevations) < 2 {
		return 0, 0
	}

	for i := 1; i < len(elevations); i++ {
		diff := elevations[i] - elevations[i-1]
		if diff > 0 {
			gain += diff
		} else {
			loss += math.Abs(diff)
		}
	}

	return gain, loss
}

// CalculateDistance вычисляет общую дистанцию в метрах по списку точек
// Использует формулу гаверсинуса (Haversine) для большой окружности
func CalculateDistance(points []Point) float64 {
	if len(points) < 2 {
		return 0
	}

	var total float64
	for i := 1; i < len(points); i++ {
		total += haversineDistance(points[i-1], points[i])
	}
	return total
}

// haversineDistance вычисляет расстояние между двумя точками в метрах
// Используется формула гаверсинуса
func haversineDistance(p1, p2 Point) float64 {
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
