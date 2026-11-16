package handlers

import (
	"github.com/go-redis/redis_rate/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/email"

	"github.com/anchoranger/harbour/internal/application/auth/services"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type AuthHandler struct {
	logger      *otelzap.Logger
	authManager *auth.AuthManager
	service     *services.AuthService
	limiter     *redis_rate.Limiter
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger, authManager *auth.AuthManager, email email.EmailClient, limiter *redis_rate.Limiter) *AuthHandler {
	return &AuthHandler{logger, authManager, services.NewService(pool, email), limiter}
}
