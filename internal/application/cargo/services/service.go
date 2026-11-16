package services

import "github.com/anchoranger/harbour/internal/infrastructure/database"

type CargoService struct {
	pool *database.Pool
}

func NewService(pool *database.Pool) *CargoService {
	return &CargoService{pool: pool}
}
