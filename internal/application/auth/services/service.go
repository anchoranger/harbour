package services

import (
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/infrastructure/email"
)

type AuthService struct {
	pool  *database.Pool
	email email.EmailClient
}

func NewService(pool *database.Pool, email email.EmailClient) *AuthService {
	return &AuthService{pool, email}
}
