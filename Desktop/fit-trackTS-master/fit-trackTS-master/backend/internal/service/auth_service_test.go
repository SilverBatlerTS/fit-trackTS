package service

import (
	"testing"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/internal/repository"
	"github.com/fittrack/api/pkg/jwt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *domain.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(id uuid.UUID) (*domain.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(email string) (*domain.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(username string) (*domain.User, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) Update(user *domain.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

// MockRefreshTokenRepository is a mock implementation of RefreshTokenRepository
type MockRefreshTokenRepository struct {
	mock.Mock
}

func (m *MockRefreshTokenRepository) Store(userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	args := m.Called(userID, tokenHash, expiresAt)
	return args.Error(0)
}

func (m *MockRefreshTokenRepository) Get(userID uuid.UUID, tokenHash string) (bool, error) {
	args := m.Called(userID, tokenHash)
	return args.Bool(0), args.Error(1)
}

func (m *MockRefreshTokenRepository) Delete(userID uuid.UUID, tokenHash string) error {
	args := m.Called(userID, tokenHash)
	return args.Error(0)
}

func (m *MockRefreshTokenRepository) DeleteAllForUser(userID uuid.UUID) error {
	args := m.Called(userID)
	return args.Error(0)
}

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name          string
		req           *RegisterRequest
		setupMocks    func(*MockUserRepository, *MockRefreshTokenRepository)
		expectedError error
	}{
		{
			name: "successful registration",
			req: &RegisterRequest{
				Email:    "test@example.com",
				Password: "password123",
				Username: "testuser",
			},
			setupMocks: func(userRepo *MockUserRepository, refreshRepo *MockRefreshTokenRepository) {
				userRepo.On("GetByEmail", "test@example.com").Return(nil, repository.ErrUserNotFound)
				userRepo.On("GetByUsername", "testuser").Return(nil, repository.ErrUserNotFound)
				userRepo.On("Create", mock.AnythingOfType("*domain.User")).Return(nil)
				refreshRepo.On("Store", mock.Anything, mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: nil,
		},
		{
			name: "user already exists by email",
			req: &RegisterRequest{
				Email:    "existing@example.com",
				Password: "password123",
				Username: "newuser",
			},
			setupMocks: func(userRepo *MockUserRepository, refreshRepo *MockRefreshTokenRepository) {
				userRepo.On("GetByEmail", "existing@example.com").Return(&domain.User{}, nil)
			},
			expectedError: ErrUserAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := new(MockUserRepository)
			refreshRepo := new(MockRefreshTokenRepository)
			tt.setupMocks(userRepo, refreshRepo)

			jwtMgr := jwt.NewManager("test-secret", "test-refresh-secret", 15*time.Minute, 7*24*time.Hour)
			authService := NewAuthService(userRepo, jwtMgr, refreshRepo)

			resp, err := authService.Register(tt.req)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.NotEmpty(t, resp.AccessToken)
				assert.NotEmpty(t, resp.RefreshToken)
				assert.NotNil(t, resp.User)
			}

			userRepo.AssertExpectations(t)
			refreshRepo.AssertExpectations(t)
		})
	}
}
