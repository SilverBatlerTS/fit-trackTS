package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewManager(t *testing.T) {
	m := NewManager("access", "refresh", time.Hour, time.Hour*24)
	assert.NotNil(t, m)
}

func TestGenerateAccessToken(t *testing.T) {
	m := NewManager("access", "refresh", time.Hour, time.Hour*24)
	token, err := m.GenerateAccessToken("user123", "testuser")
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestGenerateRefreshToken(t *testing.T) {
	m := NewManager("access", "refresh", time.Hour, time.Hour*24)
	token, err := m.GenerateRefreshToken("user123", "testuser")
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestValidateAccessToken(t *testing.T) {
	m := NewManager("access", "refresh", time.Hour, time.Hour*24)
	token, _ := m.GenerateAccessToken("user123", "testuser")
	claims, err := m.ValidateAccessToken(token)
	assert.NoError(t, err)
	assert.Equal(t, "user123", claims.UserID)
	assert.Equal(t, "testuser", claims.Username)
}

func TestValidateRefreshToken(t *testing.T) {
	m := NewManager("access", "refresh", time.Hour, time.Hour*24)
	token, _ := m.GenerateRefreshToken("user123", "testuser")
	claims, err := m.ValidateRefreshToken(token)
	assert.NoError(t, err)
	assert.Equal(t, "user123", claims.UserID)
}

func TestValidateInvalidToken(t *testing.T) {
	m := NewManager("access", "refresh", time.Hour, time.Hour*24)
	_, err := m.ValidateAccessToken("invalid-token")
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestValidateExpiredToken(t *testing.T) {
	m := NewManager("access", "refresh", time.Millisecond, time.Hour*24)
	token, _ := m.GenerateAccessToken("user123", "testuser")
	time.Sleep(10 * time.Millisecond)
	_, err := m.ValidateAccessToken(token)
	assert.ErrorIs(t, err, ErrExpiredToken)
}
