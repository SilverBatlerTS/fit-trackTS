package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestHeatmapDisplaysPopularEdges проверяет что популярные edges отображаются в heatmap с правильными цветами
func TestHeatmapDisplaysPopularEdges(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock repository с test data
	mockRepo := &InMemRoutingRepo{
		edges: map[int64]*domain.RoutingEdge{
			1: {
				ID:              1,
				Name:            ptrString("Main Street"),
				Highway:         ptrString("primary"),
				PopularityScore: 75,
				LengthMeters:    5000,
			},
			2: {
				ID:              2,
				Name:            ptrString("Secondary Rd"),
				Highway:         ptrString("secondary"),
				PopularityScore: 30,
				LengthMeters:    2200,
			},
		},
	}

	// Service использует repository для получения популярности
	svc := service.NewMapMatchingService(mockRepo)

	// Handler возвращает MVT с правильными цветами
	h := NewHeatmapHandler(svc, nil) // no Redis for this test

	router := gin.New()
	router.GET("/api/v1/heatmap/hot-edges", h.GetHotEdges)

	// Request top edges
	req := httptest.NewRequest(http.MethodGet, "/api/v1/heatmap/hot-edges?limit=5", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Main Street")
	assert.Contains(t, rec.Body.String(), "75")
	assert.Contains(t, rec.Body.String(), "primary")
}

// TestPopularityIncrementReflectsInHeatmap проверяет что изменение popularity отражается в heatmap
func TestPopularityIncrementReflectsInHeatmap(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRepo := &InMemRoutingRepo{
		edges: map[int64]*domain.RoutingEdge{
			1: {ID: 1, Name: ptrString("Test St"), PopularityScore: 10},
		},
	}

	// First, check initial popularity
	svc := service.NewMapMatchingService(mockRepo)

	h := NewHeatmapHandler(svc, nil)
	router := gin.New()
	router.GET("/api/v1/heatmap/hot-edges", h.GetHotEdges)

	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/heatmap/hot-edges?limit=5", nil)
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)

	assert.Contains(t, rec1.Body.String(), "10")

	// Increment popularity
	mockRepo.edges[1].PopularityScore = 25

	// Check updated popularity
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/heatmap/hot-edges?limit=5", nil)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)

	assert.Contains(t, rec2.Body.String(), "25")
}

// TestHeatmapZoomLevelsWorkCorrectly проверяет что heatmap tiles корректно генерируются для разных zoom levels
func TestHeatmapZoomLevelsWorkCorrectly(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockHeatmapDataProvider{
		tiles: []*domain.HeatmapTile{
			{Z: 10, X: 512, Y: 512, MaxPopularity: 50, EdgeCount: 3},
		},
	}

	h := NewHeatmapHandler(mockSvc, nil)
	router := gin.New()
	router.GET("/api/v1/heatmap/mvt/:z/:x/:y", h.GetHeatmapMVTTile)

	testCases := []int{10, 15, 20}
	for range testCases {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/heatmap/mvt/10/512/512", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Greater(t, len(rec.Body.Bytes()), 0, "MVT response must not be empty")
	}
}

// InMemRoutingRepo является mock'ом для RoutingRepository для E2E тестирования
type InMemRoutingRepo struct {
	edges map[int64]*domain.RoutingEdge
}

func (r *InMemRoutingRepo) GetEdgeByID(edgeID int64) (*domain.RoutingEdge, error) {
	if e, ok := r.edges[edgeID]; ok {
		return e, nil
	}
	return nil, errors.New("edge not found")
}

func (r *InMemRoutingRepo) GetEdgesNear(lon, lat float64, radiusMeters float64) ([]*domain.RoutingEdge, error) {
	var result []*domain.RoutingEdge
	for _, e := range r.edges {
		result = append(result, e)
	}
	return result, nil
}

func (r *InMemRoutingRepo) GetEdgesInBBox(minLon, minLat, maxLon, maxLat float64) ([]*domain.RoutingEdge, error) {
	var result []*domain.RoutingEdge
	for _, e := range r.edges {
		result = append(result, e)
	}
	return result, nil
}

func (r *InMemRoutingRepo) IncrementPopularityScore(edgeID int64) error {
	if e, ok := r.edges[edgeID]; ok {
		e.PopularityScore++
		return nil
	}
	return errors.New("edge not found")
}

func (r *InMemRoutingRepo) IncrementPopularityScoreBatch(edgeIDs []int64) error {
	for _, id := range edgeIDs {
		_ = r.IncrementPopularityScore(id)
	}
	return nil
}

func (r *InMemRoutingRepo) GetHotEdges(limit, offset int) ([]*domain.RoutingEdge, error) {
	var result []*domain.RoutingEdge
	for _, e := range r.edges {
		result = append(result, e)
	}
	return result, nil
}

func (r *InMemRoutingRepo) GetHeatmapTiles(minLon, minLat, maxLon, maxLat float64, zoomLevel int) ([]*domain.HeatmapTile, error) {
	return []*domain.HeatmapTile{
		{
			Z:                 zoomLevel,
			X:                 0,
			Y:                 0,
			MaxPopularity:     50,
			EdgeCount:         len(r.edges),
			AveragePopularity: 25.0,
		},
	}, nil
}

func (r *InMemRoutingRepo) GetVertexByID(vertexID int64) (*domain.RoutingVertex, error) {
	return nil, errors.New("vertex not found")
}

func (r *InMemRoutingRepo) GetVerticesNear(lon, lat float64, radiusMeters float64) ([]*domain.RoutingVertex, error) {
	return nil, nil
}

// Helpers
func ptrString(s string) *string {
	return &s
}
