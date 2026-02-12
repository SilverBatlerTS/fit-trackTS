package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/fittrack/api/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockHeatmapDataProvider mocks heatmap tile data for GetHeatmapMVTTile tests.
type mockHeatmapDataProvider struct {
	tiles  []*domain.HeatmapTile
	err    error
	called bool
}

func (m *mockHeatmapDataProvider) GetHeatmapData(minLon, minLat, maxLon, maxLat float64, zoom int) ([]*domain.HeatmapTile, error) {
	m.called = true
	return m.tiles, m.err
}

func (m *mockHeatmapDataProvider) GetHotEdges(limit, offset int) ([]*domain.RoutingEdge, error) {
	return nil, nil
}

func TestGetHeatmapMVTTile_CacheHit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	cachedBody := []byte("cached-mvt-tile")
	cacheKey := "heatmap:mvt:12:0:0"
	err = mr.Set(cacheKey, string(cachedBody))
	require.NoError(t, err)

	mockSvc := &mockHeatmapDataProvider{
		tiles: []*domain.HeatmapTile{
			{Z: 12, X: 0, Y: 0, AveragePopularity: 10, MaxPopularity: 20, EdgeCount: 5},
		},
	}

	h := NewHeatmapHandler(mockSvc, rdb)

	router := gin.New()
	router.GET("/api/v1/heatmap/mvt/:z/:x/:y", h.GetHeatmapMVTTile)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/heatmap/mvt/12/0/0", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/x-protobuf", rec.Header().Get("Content-Type"))
	assert.Equal(t, cachedBody, rec.Body.Bytes(), "response body must be from Redis cache")
	assert.False(t, mockSvc.called, "service must not be called on cache hit")
}

func TestGetHeatmapMVTTile_SkipCacheBypassesRedis(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	// Pre-populate cache with a value that would be returned on cache hit
	cacheKey := "heatmap:mvt:12:0:0"
	mr.Set(cacheKey, "from-cache")

	mockSvc := &mockHeatmapDataProvider{
		tiles: []*domain.HeatmapTile{
			{Z: 12, X: 0, Y: 0, AveragePopularity: 5.5, MaxPopularity: 10, EdgeCount: 2},
		},
	}

	h := NewHeatmapHandler(mockSvc, rdb)

	router := gin.New()
	router.GET("/api/v1/heatmap/mvt/:z/:x/:y", h.GetHeatmapMVTTile)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/heatmap/mvt/12/0/0?skip_cache=true", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/x-protobuf", rec.Header().Get("Content-Type"))
	assert.NotEqual(t, []byte("from-cache"), rec.Body.Bytes(), "response must not be from cache when skip_cache=true")
	assert.True(t, mockSvc.called, "service must be called when skip_cache=true")
	assert.Greater(t, len(rec.Body.Bytes()), 0, "generated MVT must be non-empty")
}
