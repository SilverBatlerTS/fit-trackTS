package geospatial

import (
	"fmt"
	"math"
)

// Point представляет географическую точку (lon, lat)
type Point struct {
	Lon float64
	Lat float64
}

// ConvertPointsToPostGISLineString конвертирует срез точек в WKB LINESTRING для PostGIS
// Точки должны быть в формате [lon, lat] (EPSG:4326)
// Примечание: здесь используется упрощённый подход. Для продакшена рассмотрите использование библиотеки go-geom
// или формирования геометрии напрямую через PostGIS ST_MakeLine в SQL
func ConvertPointsToPostGISLineString(points []Point) ([]byte, error) {
	if len(points) < 2 {
		return nil, fmt.Errorf("at least 2 points required for LINESTRING, got %d", len(points))
	}

	// Пока используем упрощённый подход: не кодируем WKB, а позволяем репозиторию собрать геометрию через SQL ST_MakeLine
	// Это заглушка — в продакшене требуется корректная генерация WKB
	return []byte{}, nil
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

	const earthRadiusM = 6371000 // Радиус Земли в метрах

	var totalDistance float64
	for i := 1; i < len(points); i++ {
		lat1 := points[i-1].Lat * math.Pi / 180
		lat2 := points[i].Lat * math.Pi / 180
		deltaLat := (points[i].Lat - points[i-1].Lat) * math.Pi / 180
		deltaLon := (points[i].Lon - points[i-1].Lon) * math.Pi / 180

		a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
			math.Cos(lat1)*math.Cos(lat2)*
				math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
		c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

		totalDistance += earthRadiusM * c
	}

	return totalDistance
}

// DecodePostGISLineString декодирует PostGIS LINESTRING WKB в набор точек
// Возвращает срез координат [lon, lat]
// ПРИМЕЧАНИЕ: это заглушка — при необходимости реализуйте через библиотеку go-geom
// func DecodePostGISLineString(wkbData []byte) ([]Point, error) {
// 	buf := bytes.NewReader(wkbData)
// 	g, err := wkb.Read(buf)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to decode LINESTRING: %w", err)
// 	}
//
// 	lineString, ok := g.(*geom.LineString)
// 	if !ok {
// 		return nil, fmt.Errorf("geometry is not a LINESTRING")
// 	}
//
// 	coords := lineString.Coords()
// 	points := make([]Point, len(coords))
// 	for i, coord := range coords {
// 		points[i] = Point{Lon: coord.X(), Lat: coord.Y()}
// 	}
//
// 	return points, nil
// }
