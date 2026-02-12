package repository

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fittrack/api/internal/domain"
)

const queryTimeout = 30 * time.Second

// RoutingRepository реализует domain.RoutingRepository с использованием pgx
type RoutingRepository struct {
	pool *pgxpool.Pool
}

// NewRoutingRepository creates a new instance of RoutingRepository
func NewRoutingRepository(pool *pgxpool.Pool) domain.RoutingRepository {
	return &RoutingRepository{
		pool: pool,
	}
}

// GetEdgeByID возвращает одно ребро по его ID
func (r *RoutingRepository) GetEdgeByID(edgeID int64) (*domain.RoutingEdge, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	edge := &domain.RoutingEdge{}

	err := r.pool.QueryRow(ctx, `
		SELECT
			id, source, target, geom, osm_id, name, highway, surface, smoothness, lit,
			maxspeed, gradient, length_meters, cost_length, reverse_cost, popularity_score,
			oneway, bicycle, foot, created_at
		FROM routing_edges
		WHERE id = $1
	`, edgeID).Scan(
		&edge.ID, &edge.Source, &edge.Target, &edge.Geometry, &edge.OSMId, &edge.Name,
		&edge.Highway, &edge.Surface, &edge.Smoothness, &edge.Lit, &edge.Maxspeed,
		&edge.Gradient, &edge.LengthMeters, &edge.CostLength, &edge.ReverseCost,
		&edge.PopularityScore, &edge.OneWay, &edge.Bicycle, &edge.Foot, &edge.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get edge: %w", err)
	}

	return edge, nil
}

// GetEdgesNear returns edges within a radius from a point
func (r *RoutingRepository) GetEdgesNear(lon, lat float64, radiusMeters float64) ([]*domain.RoutingEdge, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	// ST_DWithin on geometry(4326) uses degrees. Cast to geography to work in meters.
	rows, err := r.pool.Query(ctx, `
		SELECT
			id, source, target, geom, osm_id, name, highway, surface, smoothness, lit,
			maxspeed, gradient, length_meters, cost_length, reverse_cost, popularity_score,
			oneway, bicycle, foot, created_at
		FROM routing_edges
		WHERE ST_DWithin(
			geom::geography,
			ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
			$3
		)
		ORDER BY ST_Distance(geom::geography, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) ASC
	`, lon, lat, radiusMeters)

	if err != nil {
		return nil, fmt.Errorf("не удалось выполнить запрос ребер рядом с точкой: %w", err)
	}
	defer rows.Close()

	var edges []*domain.RoutingEdge
	for rows.Next() {
		edge := &domain.RoutingEdge{}
		err := rows.Scan(
			&edge.ID, &edge.Source, &edge.Target, &edge.Geometry, &edge.OSMId, &edge.Name,
			&edge.Highway, &edge.Surface, &edge.Smoothness, &edge.Lit, &edge.Maxspeed,
			&edge.Gradient, &edge.LengthMeters, &edge.CostLength, &edge.ReverseCost,
			&edge.PopularityScore, &edge.OneWay, &edge.Bicycle, &edge.Foot, &edge.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan edge: %w", err)
		}
		edges = append(edges, edge)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("error iterating edges: %w", rows.Err())
	}

	return edges, nil
}

// GetEdgesInBBox возвращает ребра, находящиеся в ограничивающем прямоугольнике
func (r *RoutingRepository) GetEdgesInBBox(minLon, minLat, maxLon, maxLat float64) ([]*domain.RoutingEdge, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	// Создаём bbox-полигон и используем ST_Intersects / оператор && для быстрой выборки
	rows, err := r.pool.Query(ctx, `
		SELECT
			id, source, target, geom, osm_id, name, highway, surface, smoothness, lit,
			maxspeed, gradient, length_meters, cost_length, reverse_cost, popularity_score,
			oneway, bicycle, foot, created_at
		FROM routing_edges
		WHERE geom && ST_SetSRID(
			ST_MakeBox2D(
				ST_MakePoint($1, $2),
				ST_MakePoint($3, $4)
			),
			4326
		)
	`, minLon, minLat, maxLon, maxLat)

	if err != nil {
		return nil, fmt.Errorf("не удалось выполнить запрос ребер в bbox: %w", err)
	}
	defer rows.Close()

	var edges []*domain.RoutingEdge
	for rows.Next() {
		edge := &domain.RoutingEdge{}
		err := rows.Scan(
			&edge.ID, &edge.Source, &edge.Target, &edge.Geometry, &edge.OSMId, &edge.Name,
			&edge.Highway, &edge.Surface, &edge.Smoothness, &edge.Lit, &edge.Maxspeed,
			&edge.Gradient, &edge.LengthMeters, &edge.CostLength, &edge.ReverseCost,
			&edge.PopularityScore, &edge.OneWay, &edge.Bicycle, &edge.Foot, &edge.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan edge: %w", err)
		}
		edges = append(edges, edge)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("error iterating edges: %w", rows.Err())
	}

	return edges, nil
}

// IncrementPopularityScore увеличивает показатель популярности указанного ребра
func (r *RoutingRepository) IncrementPopularityScore(edgeID int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	result, err := r.pool.Exec(ctx, `
		UPDATE routing_edges
		SET popularity_score = popularity_score + 1
		WHERE id = $1
	`, edgeID)

	if err != nil {
		return fmt.Errorf("не удалось увеличить показатель популярности: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("edge not found: %d", edgeID)
	}

	return nil
}

// IncrementPopularityScoreBatch увеличивает популярность для нескольких ребер за один запрос
func (r *RoutingRepository) IncrementPopularityScoreBatch(edgeIDs []int64) error {
	if len(edgeIDs) == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	// Используем CASE для увеличения значений всех ребер в одном запросе
	caseStmt := "CASE id "
	args := []interface{}{}
	for i, edgeID := range edgeIDs {
		caseStmt += fmt.Sprintf("WHEN $%d THEN popularity_score + 1 ", i+1)
		args = append(args, edgeID)
	}
	caseStmt += "ELSE popularity_score END"

	query := fmt.Sprintf(`
		UPDATE routing_edges
		SET popularity_score = %s
		WHERE id = ANY($%d)
	`, caseStmt, len(edgeIDs)+1)

	args = append(args, edgeIDs)

	result, err := r.pool.Exec(ctx, query, args...)

	if err != nil {
		return fmt.Errorf("не удалось пакетно увеличить показатели популярности: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("не найдено ребер для обновления")
	}

	return nil
}

// GetHotEdges возвращает ребра, отсортированные по убыванию популярности
func (r *RoutingRepository) GetHotEdges(limit, offset int) ([]*domain.RoutingEdge, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	rows, err := r.pool.Query(ctx, `
		SELECT
			id, source, target, geom, osm_id, name, highway, surface, smoothness, lit,
			maxspeed, gradient, length_meters, cost_length, reverse_cost, popularity_score,
			oneway, bicycle, foot, created_at
		FROM routing_edges
		WHERE popularity_score > 0
		ORDER BY popularity_score DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)

	if err != nil {
		return nil, fmt.Errorf("не удалось выполнить запрос горячих ребер: %w", err)
	}
	defer rows.Close()

	var edges []*domain.RoutingEdge
	for rows.Next() {
		edge := &domain.RoutingEdge{}
		err := rows.Scan(
			&edge.ID, &edge.Source, &edge.Target, &edge.Geometry, &edge.OSMId, &edge.Name,
			&edge.Highway, &edge.Surface, &edge.Smoothness, &edge.Lit, &edge.Maxspeed,
			&edge.Gradient, &edge.LengthMeters, &edge.CostLength, &edge.ReverseCost,
			&edge.PopularityScore, &edge.OneWay, &edge.Bicycle, &edge.Foot, &edge.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan edge: %w", err)
		}
		edges = append(edges, edge)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("error iterating edges: %w", rows.Err())
	}

	return edges, nil
}

// GetHeatmapTiles возвращает агрегированные данные тепловой карты для bbox
func (r *RoutingRepository) GetHeatmapTiles(minLon, minLat, maxLon, maxLat float64, zoomLevel int) ([]*domain.HeatmapTile, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	// Получаем все edges в пределах bbox, агрегирование по тайлам выполняется в Go
	rows, err := r.pool.Query(ctx, `
		SELECT 
			ST_X(ST_Centroid(geom)) AS lon,
			ST_Y(ST_Centroid(geom)) AS lat,
			ROUND(AVG(popularity_score)::numeric, 2)::float8 AS avg_popularity,
			MAX(popularity_score) AS max_popularity,
			COUNT(*) AS edge_count
		FROM routing_edges
		WHERE geom && ST_SetSRID(
			ST_MakeBox2D(
				ST_MakePoint($1, $2),
				ST_MakePoint($3, $4)
			),
			4326
		)
		GROUP BY ST_X(ST_Centroid(geom)), ST_Y(ST_Centroid(geom))
	`, minLon, minLat, maxLon, maxLat)

	if err != nil {
		return nil, fmt.Errorf("не удалось получить тайлы тепловой карты: %w", err)
	}
	defer rows.Close()

	// Агрегируем по тайлам в памяти
	tileMap := make(map[string]*domain.HeatmapTile)

	for rows.Next() {
		var lon, lat, avgPop float64
		var maxPop int
		var edgeCount int64

		err := rows.Scan(&lon, &lat, &avgPop, &maxPop, &edgeCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan edge: %w", err)
		}

		// Вычисляем tile координаты из lon/lat
		x, y := lonLatToTileCoord(lon, lat, zoomLevel)

		// Создаем ключ для агрегации
		key := fmt.Sprintf("%d_%d_%d", zoomLevel, x, y)

		if tile, exists := tileMap[key]; exists {
			// Обновляем агреганы для существующего тайла
			tile.AveragePopularity = (tile.AveragePopularity*float64(tile.EdgeCount) + avgPop) / float64(tile.EdgeCount+int(edgeCount))
			if maxPop > tile.MaxPopularity {
				tile.MaxPopularity = maxPop
			}
			tile.EdgeCount += int(edgeCount)
		} else {
			// Создаем новый тайл
			tileMap[key] = &domain.HeatmapTile{
				Z:                 zoomLevel,
				X:                 x,
				Y:                 y,
				AveragePopularity: avgPop,
				MaxPopularity:     maxPop,
				EdgeCount:         int(edgeCount),
			}
		}
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("error iterating edges: %w", rows.Err())
	}

	// Преобразуем map в slice и сортируем
	tiles := make([]*domain.HeatmapTile, 0, len(tileMap))
	for _, tile := range tileMap {
		tiles = append(tiles, tile)
	}

	// Сортируем по z, x, y для консистентности
	sort.Slice(tiles, func(i, j int) bool {
		if tiles[i].Z != tiles[j].Z {
			return tiles[i].Z < tiles[j].Z
		}
		if tiles[i].X != tiles[j].X {
			return tiles[i].X < tiles[j].X
		}
		return tiles[i].Y < tiles[j].Y
	})

	return tiles, nil
}

// lonLatToTileCoord преобразует долготу и широту в координаты тайла Web Mercator
func lonLatToTileCoord(lon, lat float64, z int) (x, y int) {
	n := math.Pow(2, float64(z))
	x = int(math.Floor((lon + 180) / 360 * n))

	// Преобразуем широту в радианы
	latRad := lat * math.Pi / 180
	// Вычисляем y используя Web Mercator проекцию
	y = int(math.Floor((1 - math.Log(math.Tan(latRad)+1/math.Cos(latRad))/math.Pi) / 2 * n))

	// Ограничиваем x и y в валидные диапазоны
	maxTile := int(n)
	if x >= maxTile {
		x = maxTile - 1
	}
	if x < 0 {
		x = 0
	}
	if y >= maxTile {
		y = maxTile - 1
	}
	if y < 0 {
		y = 0
	}

	return x, y
}

// GetVertexByID возвращает вершину по её ID
func (r *RoutingRepository) GetVertexByID(vertexID int64) (*domain.RoutingVertex, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	vertex := &domain.RoutingVertex{}

	err := r.pool.QueryRow(ctx, `
		SELECT id, geom, cnt, chk, ein, eout
		FROM routing_vertices
		WHERE id = $1
	`, vertexID).Scan(
		&vertex.ID, &vertex.Geometry, &vertex.Cnt, &vertex.Chk, &vertex.Ein, &vertex.Eout,
	)

	if err != nil {
		return nil, fmt.Errorf("не удалось получить вершину: %w", err)
	}

	return vertex, nil
}

// GetVerticesNear возвращает вершины в радиусе от точки
func (r *RoutingRepository) GetVerticesNear(lon, lat float64, radiusMeters float64) ([]*domain.RoutingVertex, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	rows, err := r.pool.Query(ctx, `
		SELECT id, geom, cnt, chk, ein, eout
		FROM routing_vertices
		WHERE ST_DWithin(
			geom,
			ST_SetSRID(ST_MakePoint($1, $2), 4326),
			$3
		)
		ORDER BY ST_Distance(geom, ST_SetSRID(ST_MakePoint($1, $2), 4326)) ASC
	`, lon, lat, radiusMeters)

	if err != nil {
		return nil, fmt.Errorf("не удалось выполнить запрос вершин рядом с точкой: %w", err)
	}
	defer rows.Close()

	var vertices []*domain.RoutingVertex
	for rows.Next() {
		vertex := &domain.RoutingVertex{}
		err := rows.Scan(
			&vertex.ID, &vertex.Geometry, &vertex.Cnt, &vertex.Chk, &vertex.Ein, &vertex.Eout,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan vertex: %w", err)
		}
		vertices = append(vertices, vertex)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("ошибка при переборе вершин: %w", rows.Err())
	}

	return vertices, nil
}
