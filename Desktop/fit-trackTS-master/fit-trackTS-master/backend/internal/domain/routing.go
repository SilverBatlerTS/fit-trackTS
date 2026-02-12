package domain

import "time"

// RoutingEdge представляет ребро в графе маршрутов (на основе данных OSM)
type RoutingEdge struct {
	ID              int64     `json:"id"`
	Source          int64     `json:"source"`
	Target          int64     `json:"target"`
	Geometry        []byte    `json:"-"` // Геометрия PostGIS (WKB формат)
	OSMId           *int64    `json:"osm_id,omitempty"`
	Name            *string   `json:"name,omitempty"`
	Highway         *string   `json:"highway,omitempty"`
	Surface         *string   `json:"surface,omitempty"`
	Smoothness      *string   `json:"smoothness,omitempty"`
	Lit             *bool     `json:"lit,omitempty"`
	Maxspeed        *int      `json:"maxspeed,omitempty"`
	Gradient        *float64  `json:"gradient,omitempty"`
	LengthMeters    float64   `json:"length_meters"`
	CostLength      float64   `json:"cost_length"`
	ReverseCost     *float64  `json:"reverse_cost,omitempty"`
	PopularityScore int       `json:"popularity_score"`
	OneWay          *string   `json:"oneway,omitempty"`
	Bicycle         *string   `json:"bicycle,omitempty"`
	Foot            *string   `json:"foot,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// RoutingVertex представляет вершину в графе маршрутов
type RoutingVertex struct {
	ID       int64  `json:"id"`
	Geometry []byte `json:"-"` // Геометрия PostGIS (WKB формат)
	Cnt      *int   `json:"cnt,omitempty"`
	Chk      *int   `json:"chk,omitempty"`
	Ein      *int   `json:"ein,omitempty"`
	Eout     *int   `json:"eout,omitempty"`
}

// HeatmapTile представляет агрегированные данные популярности для визуализации тепловой карты
type HeatmapTile struct {
	Z                 int     `json:"z"`                  // Уровень зума
	X                 int     `json:"x"`                  // Столбец тайла
	Y                 int     `json:"y"`                  // Строка тайла
	AveragePopularity float64 `json:"average_popularity"` // Средняя оценка популярности в тайле
	MaxPopularity     int     `json:"max_popularity"`     // Максимальная оценка популярности в тайле
	EdgeCount         int     `json:"edge_count"`         // Количество ребер в тайле
	Data              []byte  `json:"data,omitempty"`     // MVT (Mapbox Vector Tile) - закодированные данные
}

// RoutingRepository определяет интерфейс доступа к данным ребер маршрута
type RoutingRepository interface {
	// GetEdgeByID возвращает ребро по ID
	GetEdgeByID(edgeID int64) (*RoutingEdge, error)

	// GetEdgesNear возвращает ребра в радиусе от точки
	// lon, lat: координаты в EPSG:4326
	// radiusMeters: радиус поиска в метрах
	GetEdgesNear(lon, lat float64, radiusMeters float64) ([]*RoutingEdge, error)

	// GetEdgesInBBox возвращает ребра в пределах ограничивающего прямоугольника
	// minLon, minLat, maxLon, maxLat: координаты bbox в EPSG:4326
	GetEdgesInBBox(minLon, minLat, maxLon, maxLat float64) ([]*RoutingEdge, error)

	// IncrementPopularityScore увеличивает показатель популярности ребра
	IncrementPopularityScore(edgeID int64) error

	// IncrementPopularityScoreBatch увеличивает популярность для нескольких ребер
	IncrementPopularityScoreBatch(edgeIDs []int64) error

	// GetHotEdges возвращает ребра, отсортированные по популярности
	// limit: максимальное число ребер
	// offset: смещение для пагинации
	GetHotEdges(limit, offset int) ([]*RoutingEdge, error)

	// GetHeatmapTiles возвращает агрегированные данные тепловой карты для bbox
	// minLon, minLat, maxLon, maxLat: bbox в EPSG:4326
	// zoomLevel: уровень зума для агрегации тайлов (обычно 12-16)
	GetHeatmapTiles(minLon, minLat, maxLon, maxLat float64, zoomLevel int) ([]*HeatmapTile, error)

	// GetVertexByID возвращает вершину по ID
	GetVertexByID(vertexID int64) (*RoutingVertex, error)

	// GetVerticesNear возвращает вершины в радиусе от точки
	GetVerticesNear(lon, lat float64, radiusMeters float64) ([]*RoutingVertex, error)
}
