package domain

import (
	"time"

	"github.com/google/uuid"
)

// RouteType represents the type of route optimization
type RouteType string

const (
	RouteTypeRoadBike RouteType = "road_bike"
	RouteTypeMTB      RouteType = "mtb"
	RouteTypeSafety   RouteType = "safety"
)

// Route represents a route entity in the domain
type Route struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name"`
	RouteType   RouteType `json:"route_type"`
	StartPoint  []float64 `json:"start_point"`  // [lon, lat]
	EndPoint    []float64 `json:"end_point"`    // [lon, lat]
	Geometry    []byte    `json:"-"`             // PostGIS geometry (WKB format)
	DistanceMeters float64 `json:"distance_meters"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RouteRepository defines the interface for route data access
type RouteRepository interface {
	Create(route *Route) error
	GetByID(id uuid.UUID) (*Route, error)
	GetByUserID(userID uuid.UUID, limit, offset int) ([]*Route, error)
	Update(route *Route) error
	Delete(id uuid.UUID) error
}
