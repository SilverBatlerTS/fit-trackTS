package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
)

const mvtCacheTTL = 1 * time.Hour
const mvtCacheKeyPrefix = "heatmap:mvt"

// heatmapDataProvider fetches tile data and hot edges for heatmap endpoints.
// *service.MapMatchingService implements it.
type heatmapDataProvider interface {
	GetHeatmapData(minLon, minLat, maxLon, maxLat float64, zoom int) ([]*domain.HeatmapTile, error)
	GetHotEdges(limit, offset int) ([]*domain.RoutingEdge, error)
}

// HeatmapHandler handles heatmap-related HTTP requests
type HeatmapHandler struct {
	heatmapService heatmapDataProvider
	redis          *redis.Client // optional; nil disables MVT cache
}

// NewHeatmapHandler creates a new instance of HeatmapHandler.
// redisClient may be nil to disable MVT tile caching.
// Call with service.NewMapMatchingService(routingRepo) from main.
func NewHeatmapHandler(provider heatmapDataProvider, redisClient *redis.Client) *HeatmapHandler {
	return &HeatmapHandler{
		heatmapService: provider,
		redis:          redisClient,
	}
}

// GetHeatmapTilesRequest represents a request for heatmap tiles
type GetHeatmapTilesRequest struct {
	MinLon    float64 `form:"minLon,default=0" binding:"required"`
	MinLat    float64 `form:"minLat,default=0" binding:"required"`
	MaxLon    float64 `form:"maxLon,default=0" binding:"required"`
	MaxLat    float64 `form:"maxLat,default=0" binding:"required"`
	ZoomLevel int     `form:"z,default=12" binding:"gte=0,lte=28"`
}

// HeatmapTileResponse represents a single heatmap tile
type HeatmapTileResponse struct {
	Z                 int     `json:"z"`
	X                 int     `json:"x"`
	Y                 int     `json:"y"`
	AveragePopularity float64 `json:"avg_popularity"`
	MaxPopularity     int     `json:"max_popularity"`
	EdgeCount         int     `json:"edge_count"`
}

// GetHeatmapTiles returns heatmap tiles for a bounding box
// GET /api/v1/heatmap/tiles?minLon=-180&minLat=-85&maxLon=180&maxLat=85&z=12
func (h *HeatmapHandler) GetHeatmapTiles(c *gin.Context) {
	var req GetHeatmapTilesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate bounds
	if req.MinLon >= req.MaxLon || req.MinLat >= req.MaxLat {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bounds: minLon must be < maxLon and minLat must be < maxLat"})
		return
	}

	// Clamp bounds to valid Web Mercator range
	const maxLat = 85.051129
	if req.MinLat < -maxLat {
		req.MinLat = -maxLat
	}
	if req.MaxLat > maxLat {
		req.MaxLat = maxLat
	}
	if req.MinLon < -180 {
		req.MinLon = -180
	}
	if req.MaxLon > 180 {
		req.MaxLon = 180
	}

	tiles, err := h.heatmapService.GetHeatmapData(
		req.MinLon, req.MinLat, req.MaxLon, req.MaxLat, req.ZoomLevel,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert domain tiles to response format
	response := make([]HeatmapTileResponse, len(tiles))
	for i, tile := range tiles {
		response[i] = HeatmapTileResponse{
			Z:                 tile.Z,
			X:                 tile.X,
			Y:                 tile.Y,
			AveragePopularity: tile.AveragePopularity,
			MaxPopularity:     tile.MaxPopularity,
			EdgeCount:         tile.EdgeCount,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": response,
		"bounds": gin.H{
			"minLon": req.MinLon,
			"minLat": req.MinLat,
			"maxLon": req.MaxLon,
			"maxLat": req.MaxLat,
		},
		"zoom": req.ZoomLevel,
	})
}

// GetHeatmapMVTTile returns an MVT tile for the heatmap.
// GET /api/v1/heatmap/mvt/:z/:x/:y
// Query: skip_cache=true — bypass Redis cache and regenerate tile.
func (h *HeatmapHandler) GetHeatmapMVTTile(c *gin.Context) {
	z, err := strconv.Atoi(c.Param("z"))
	if err != nil || z < 0 || z > 28 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid zoom level"})
		return
	}

	x, err := strconv.Atoi(c.Param("x"))
	if err != nil || x < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tile x coordinate"})
		return
	}

	y, err := strconv.Atoi(c.Param("y"))
	if err != nil || y < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tile y coordinate"})
		return
	}

	skipCache := c.Query("skip_cache") == "true"
	ctx := c.Request.Context()
	cacheKey := fmt.Sprintf("%s:%d:%d:%d", mvtCacheKeyPrefix, z, x, y)

	// Try cache (unless skip_cache=true or Redis not configured)
	if h.redis != nil && !skipCache {
		cached, err := h.redis.Get(ctx, cacheKey).Bytes()
		if err == nil {
			c.Data(http.StatusOK, "application/x-protobuf", cached)
			return
		}
		// redis.Nil = miss; other errors fall through to generate
	}

	// Generate MVT tile
	rawBytes, err := h.generateMVTTile(z, x, y)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Store in cache (TTL 5 min)
	if h.redis != nil {
		_ = h.redis.Set(ctx, cacheKey, rawBytes, mvtCacheTTL).Err()
	}

	c.Data(http.StatusOK, "application/x-protobuf", rawBytes)
}

// generateMVTTile builds MVT bytes for tile (z,x,y). Used by GetHeatmapMVTTile.
func (h *HeatmapHandler) generateMVTTile(z, x, y int) ([]byte, error) {
	tile := geospatial.TileCoord{Z: z, X: x, Y: y}
	bounds := geospatial.TileCoordToBounds(tile)

	tiles, err := h.heatmapService.GetHeatmapData(
		bounds.MinLng, bounds.MinLat, bounds.MaxLng, bounds.MaxLat, z,
	)
	if err != nil {
		return nil, err
	}

	features := make([]*geospatial.MVTFeature, len(tiles))
	var maxPopularity int
	for _, t := range tiles {
		if t.MaxPopularity > maxPopularity {
			maxPopularity = t.MaxPopularity
		}
	}

	for i, t := range tiles {
		tileLng, tileLat := geospatial.TileCoordToLatLng(geospatial.TileCoord{Z: z, X: t.X, Y: t.Y})
		geometry := geospatial.EncodePointGeometry(tileLng, tileLat, tile, 4096)
		r, g, b := geospatial.EncodePopularityColor(t.MaxPopularity, maxPopularity)

		features[i] = &geospatial.MVTFeature{
			ID:   int64(i),
			Type: 1,
			Tags: map[string]interface{}{
				"avg_popularity": t.AveragePopularity,
				"max_popularity": t.MaxPopularity,
				"edge_count":     t.EdgeCount,
				"color_r":        r,
				"color_g":        g,
				"color_b":        b,
			},
			Geometry: geometry,
		}
	}

	rawBytes, err := geospatial.EncodeMVTTile(features, "heatmap")
	if err != nil {
		return nil, fmt.Errorf("failed to encode MVT tile: %w", err)
	}
	return rawBytes, nil
}

// GetHotEdgesRequest represents a request for hot edges
type GetHotEdgesRequest struct {
	Limit  int `form:"limit,default=100" binding:"gt=0,lte=1000"`
	Offset int `form:"offset,default=0" binding:"gte=0"`
}

// HotEdgeResponse represents a hot edge
type HotEdgeResponse struct {
	ID              int64   `json:"id"`
	Name            *string `json:"name,omitempty"`
	Highway         *string `json:"highway,omitempty"`
	PopularityScore int     `json:"popularity_score"`
	LengthMeters    float64 `json:"length_meters"`
	Surface         *string `json:"surface,omitempty"`
	MaxSpeed        *int    `json:"maxspeed,omitempty"`
}

// GetHotEdges returns the most popular routing edges
// GET /api/v1/heatmap/hot-edges?limit=100&offset=0
func (h *HeatmapHandler) GetHotEdges(c *gin.Context) {
	var req GetHotEdgesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	edges, err := h.heatmapService.GetHotEdges(req.Limit, req.Offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := make([]HotEdgeResponse, len(edges))
	for i, edge := range edges {
		response[i] = HotEdgeResponse{
			ID:              edge.ID,
			Name:            edge.Name,
			Highway:         edge.Highway,
			PopularityScore: edge.PopularityScore,
			LengthMeters:    edge.LengthMeters,
			Surface:         edge.Surface,
			MaxSpeed:        edge.Maxspeed,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": response,
		"pagination": gin.H{
			"limit":  req.Limit,
			"offset": req.Offset,
		},
	})
}

// GlobalStatsResponse represents global heatmap statistics
type GlobalStatsResponse struct {
	TotalActivities     int     `json:"total_activities"`
	TotalDistanceKm     float64 `json:"total_distance_km"`
	TotalEdgesCovered   int     `json:"total_edges_covered"`
	AveragePopularity   float64 `json:"average_popularity"`
	MaxPopularity       int     `json:"max_popularity"`
	MostPopularEdgeID   int64   `json:"most_popular_edge_id"`
	MostPopularEdgeName *string `json:"most_popular_edge_name,omitempty"`
}

// GetGlobalStats returns global heatmap statistics
// GET /api/v1/heatmap/stats
func (h *HeatmapHandler) GetGlobalStats(c *gin.Context) {
	// Get top edge with highest popularity
	edges, err := h.heatmapService.GetHotEdges(1, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	stats := GlobalStatsResponse{}
	if len(edges) > 0 {
		stats.MostPopularEdgeID = edges[0].ID
		stats.MostPopularEdgeName = edges[0].Name
		stats.MaxPopularity = edges[0].PopularityScore
	}

	c.JSON(http.StatusOK, stats)
}

// DebugGenerateTestData generates test heatmap data for demonstration
// POST /api/v1/heatmap/debug/generate-test-data
func (h *HeatmapHandler) DebugGenerateTestData(c *gin.Context) {
	// This is a debug endpoint only - in production, data comes from actual activities
	testEdges := []map[string]interface{}{
		{
			"osm_id":     123456,
			"highway":    "residential",
			"surface":    "asphalt",
			"geom":       "SRID=4326;LINESTRING(13.40 52.52, 13.41 52.53)",
			"popularity": 75,
		},
		{
			"osm_id":     123457,
			"highway":    "primary",
			"surface":    "asphalt",
			"geom":       "SRID=4326;LINESTRING(13.41 52.53, 13.42 52.54)",
			"popularity": 45,
		},
		{
			"osm_id":     123458,
			"highway":    "secondary",
			"surface":    "gravel",
			"geom":       "SRID=4326;LINESTRING(13.42 52.54, 13.40 52.52)",
			"popularity": 30,
		},
	}

	// Note: In real implementation, you would insert these into the database
	// For now, we return them so the frontend knows test data is available
	c.JSON(http.StatusOK, gin.H{
		"message":    "Test data ready. Insert into routing_edges table in production.",
		"test_edges": testEdges,
		"note":       "This endpoint is for development only",
	})
}
