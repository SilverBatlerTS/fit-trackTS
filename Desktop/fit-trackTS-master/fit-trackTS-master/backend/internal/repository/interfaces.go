package repository

import "github.com/fittrack/api/internal/domain"

// Repositories holds all repository interfaces
type Repositories struct {
	User     domain.UserRepository
	Activity domain.ActivityRepository
	Route    domain.RouteRepository
}
