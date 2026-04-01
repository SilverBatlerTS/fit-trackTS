package handler

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/fittrack/api/internal/service"
	"github.com/fittrack/api/pkg/geospatial"
	"github.com/gin-gonic/gin"
)

// RoutingHandler handles route-related HTTP requests
type RoutingHandler struct {
	routingService *service.RoutingService
}

// NewRoutingHandler creates a new routing handler
func NewRoutingHandler(routingService *service.RoutingService) *RoutingHandler {
	return &RoutingHandler{
		routingService: routingService,
	}
}

// FindRouteRequest represents the request to find a route
type FindRouteRequest struct {
	StartLon  float64 `json:"start_lon" binding:"required"`
	StartLat  float64 `json:"start_lat" binding:"required"`
	EndLon    float64 `json:"end_lon" binding:"required"`
	EndLat    float64 `json:"end_lat" binding:"required"`
	RouteType string  `json:"route_type" binding:"required,oneof=road_bike mtb safety"`
}

// FindRouteResponse represents the route finding response
type FindRouteResponse struct {
	ID               string      `json:"id"`
	StartPoint       interface{} `json:"start_point"`
	EndPoint         interface{} `json:"end_point"`
	Geometry         interface{} `json:"geometry"`
	DistanceMeters   float64     `json:"distance_meters"`
	Cost             float64     `json:"cost"`
	EstimatedTimeMin float64     `json:"estimated_time_minutes"`
	RouteType        string      `json:"route_type"`
}

// FindRoute handles POST /api/v1/routes - finds a route between two points
// @Summary Find optimal route
// @Description Find the shortest/best route between two points based on route type
// @Tags routes
// @Accept json
// @Produce json
// @Param body body FindRouteRequest true "Route parameters"
// @Success 200 {object} FindRouteResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /routes [post]
func (h *RoutingHandler) FindRoute(c *gin.Context) {
	var req FindRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[RoutingHandler] Invalid request: %v", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "INVALID_REQUEST: " + err.Error(),
		})
		return
	}

	// Validate coordinates
	startPoint := geospatial.Point{Lon: req.StartLon, Lat: req.StartLat}
	endPoint := geospatial.Point{Lon: req.EndLon, Lat: req.EndLat}
	if !startPoint.IsValid() || !endPoint.IsValid() {
		log.Printf("[RoutingHandler] Invalid coordinates: start (%.4f, %.4f), end (%.4f, %.4f)",
			req.StartLon, req.StartLat, req.EndLon, req.EndLat)
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "INVALID_COORDINATES: must be latitude (-90 to 90) and longitude (-180 to 180)",
		})
		return
	}

	// Create service request
	serviceReq := &service.RouteRequest{
		StartLon:  req.StartLon,
		StartLat:  req.StartLat,
		EndLon:    req.EndLon,
		EndLat:    req.EndLat,
		RouteType: service.RouteType(req.RouteType),
	}

	// Find route
	log.Printf("[RoutingHandler] Finding %s route from (%.4f, %.4f) to (%.4f, %.4f)",
		req.RouteType, req.StartLon, req.StartLat, req.EndLon, req.EndLat)

	route, err := h.routingService.FindRoute(c.Request.Context(), serviceReq)
	if err != nil {
		log.Printf("[RoutingHandler] Route finding error: %v", err)

		statusCode := http.StatusInternalServerError
		errorCode := "ROUTE_NOT_FOUND"

		if errors.Is(err, context.DeadlineExceeded) {
			statusCode = http.StatusRequestTimeout
			errorCode = "TIMEOUT"
		} else if errors.Is(err, service.ErrNoRouteFound) {
			statusCode = http.StatusNotFound
			errorCode = "NO_ROUTE"
		}

		c.JSON(statusCode, ErrorResponse{
			Error: errorCode + ": " + err.Error(),
		})
		return
	}

	// Return route
	response := FindRouteResponse{
		ID:               route.ID,
		StartPoint:       route.StartPoint,
		EndPoint:         route.EndPoint,
		Geometry:         route.Geometry,
		DistanceMeters:   route.DistanceMeters,
		Cost:             route.Cost,
		EstimatedTimeMin: route.EstimatedTimeMin,
		RouteType:        string(route.RouteType),
	}

	c.JSON(http.StatusOK, response)
}

// OptimizeRoute handles PUT /api/v1/routes/:id - optimizes an existing route
// @Summary Optimize route
// @Description Re-optimize an existing route (e.g., for traffic updates)
// @Tags routes
// @Accept json
// @Produce json
// @Param id path string true "Route ID"
// @Param body body FindRouteRequest true "Route parameters"
// @Success 200 {object} FindRouteResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /routes/{id} [put]
func (h *RoutingHandler) OptimizeRoute(c *gin.Context) {
	routeID := c.Param("id")
	if routeID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "INVALID_ID: route ID is required",
		})
		return
	}

	var req FindRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[RoutingHandler] Invalid request for route %s: %v", routeID, err)
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "INVALID_REQUEST: " + err.Error(),
		})
		return
	}

	// Validate coordinates
	startPoint := geospatial.Point{Lon: req.StartLon, Lat: req.StartLat}
	endPoint := geospatial.Point{Lon: req.EndLon, Lat: req.EndLat}
	if !startPoint.IsValid() || !endPoint.IsValid() {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "INVALID_COORDINATES: must be latitude (-90 to 90) and longitude (-180 to 180)",
		})
		return
	}

	// Create service request
	serviceReq := &service.RouteRequest{
		StartLon:  req.StartLon,
		StartLat:  req.StartLat,
		EndLon:    req.EndLon,
		EndLat:    req.EndLat,
		RouteType: service.RouteType(req.RouteType),
	}

	// Update route
	log.Printf("[RoutingHandler] Optimizing route %s", routeID)

	route, err := h.routingService.UpdateRoute(c.Request.Context(), routeID, serviceReq)
	if err != nil {
		log.Printf("[RoutingHandler] Route optimization error: %v", err)

		statusCode := http.StatusInternalServerError
		errorCode := "ROUTE_UPDATE_FAILED"

		if errors.Is(err, context.DeadlineExceeded) {
			statusCode = http.StatusRequestTimeout
			errorCode = "TIMEOUT"
		}

		c.JSON(statusCode, ErrorResponse{
			Error: errorCode + ": " + err.Error(),
		})
		return
	}

	// Return optimized route
	response := FindRouteResponse{
		ID:               route.ID,
		StartPoint:       route.StartPoint,
		EndPoint:         route.EndPoint,
		Geometry:         route.Geometry,
		DistanceMeters:   route.DistanceMeters,
		Cost:             route.Cost,
		EstimatedTimeMin: route.EstimatedTimeMin,
		RouteType:        string(route.RouteType),
	}

	c.JSON(http.StatusOK, response)
}

// GetRouteDetails handles GET /api/v1/routes/:id - retrieves route details
// @Summary Get route details
// @Description Retrieve details of a previously found route
// @Tags routes
// @Accept json
// @Produce json
// @Param id path string true "Route ID"
// @Success 200 {object} FindRouteResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /routes/{id} [get]
func (h *RoutingHandler) GetRouteDetails(c *gin.Context) {
	routeID := c.Param("id")
	if routeID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "INVALID_ID: route ID is required",
		})
		return
	}

	log.Printf("[RoutingHandler] Retrieving route details for %s", routeID)

	// Get route geometry
	geometry, err := h.routingService.GetRouteGeometry(c.Request.Context(), routeID)
	if err != nil {
		log.Printf("[RoutingHandler] Route retrieval error: %v", err)
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error: "ROUTE_NOT_FOUND: route not found or expired",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":       routeID,
		"geometry": geometry,
	})
}
