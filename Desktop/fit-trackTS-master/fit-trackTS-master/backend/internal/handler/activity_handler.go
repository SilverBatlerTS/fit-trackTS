package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ActivityHandler handles activity HTTP requests
type ActivityHandler struct {
	activityService *service.ActivityService
}

// NewActivityHandler creates a new activity handler
func NewActivityHandler(activityService *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{activityService: activityService}
}

// Upload handles activity file upload
// @Summary Upload activity file
// @Tags activities
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Activity file (FIT, GPX, or TCX)"
// @Success 202 {object} service.UploadResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/activities/upload [post]
func (h *ActivityHandler) Upload(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userIDStr, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "user not authenticated"})
		return
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid user ID"})
		return
	}

	// Get file from form
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "file is required"})
		return
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "failed to open file"})
		return
	}
	defer src.Close()

	// Read file data
	const maxUploadBytes = 60 * 1024 * 1024
	limited := io.LimitReader(src, maxUploadBytes+1)
	fileData, err := io.ReadAll(limited)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "failed to read file"})
		return
	}
	if len(fileData) > maxUploadBytes {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "file too large"})
		return
	}

	// Determine file type from extension
	fileType := ""
	if len(file.Filename) > 4 {
		ext := file.Filename[len(file.Filename)-3:]
		switch ext {
		case "fit", "FIT":
			fileType = "fit"
		case "gpx", "GPX":
			fileType = "gpx"
		case "tcx", "TCX":
			fileType = "tcx"
		}
	}

	if fileType == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "unsupported file type (must be .fit, .gpx, or .tcx)"})
		return
	}

	// Upload activity
	req := &service.UploadRequest{
		UserID:   userID,
		FileData: fileData,
		FileName: file.Filename,
		FileType: fileType,
	}

	resp, err := h.activityService.UploadActivity(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, resp)
}

// List handles listing activities for a user
// @Summary List user activities
// @Tags activities
// @Produce json
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Param sport_type query string false "Filter by sport type"
// @Success 200 {object} ListActivitiesResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/activities [get]
func (h *ActivityHandler) List(c *gin.Context) {
	// Get user ID from context
	userIDStr, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "user not authenticated"})
		return
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid user ID"})
		return
	}

	// Parse query parameters
	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit < 1 || limit > 100 {
			limit = 20
		}
	}

	offset := 0
	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			offset = 0
		}
	}

	var sportType *domain.SportType
	if sportTypeStr := c.Query("sport_type"); sportTypeStr != "" {
		st := domain.SportType(sportTypeStr)
		sportType = &st
	}

	// Get activities
	activities, total, err := h.activityService.GetActivities(userID, limit, offset, sportType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, ListActivitiesResponse{
		Activities: activities,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
	})
}

// Get handles getting a single activity (only if it belongs to the authenticated user)
// @Summary Get activity by ID
// @Tags activities
// @Produce json
// @Param id path string true "Activity ID"
// @Success 200 {object} domain.Activity
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/activities/{id} [get]
func (h *ActivityHandler) Get(c *gin.Context) {
	userIDStr, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "user not authenticated"})
		return
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid user ID"})
		return
	}

	activityID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid activity ID"})
		return
	}

	activity, err := h.activityService.GetActivityForUser(activityID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "activity not found"})
		return
	}

	c.JSON(http.StatusOK, activity)
}

// GetGeometry returns activity geometry as GeoJSON (only for the authenticated user's activity)
// @Summary Get activity geometry (GeoJSON)
// @Tags activities
// @Produce json
// @Param id path string true "Activity ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/activities/{id}/geometry [get]
func (h *ActivityHandler) GetGeometry(c *gin.Context) {
	userIDStr, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "user not authenticated"})
		return
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid user ID"})
		return
	}

	activityID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid activity ID"})
		return
	}

	activity, err := h.activityService.GetActivityForUser(activityID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "activity not found"})
		return
	}

	geoJSON, err := h.activityService.GetActivityGeometryGeoJSON(activity.ID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"geometry": geoJSON})
}

// ListActivitiesResponse represents the response for listing activities
type ListActivitiesResponse struct {
	Activities []*domain.Activity `json:"activities"`
	Total      int                `json:"total"`
	Limit      int                `json:"limit"`
	Offset     int                `json:"offset"`
}
