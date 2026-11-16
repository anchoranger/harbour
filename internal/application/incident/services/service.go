package services

import (
	notificationservices "github.com/anchoranger/harbour/internal/application/notification/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type IncidentService struct {
	pool                 *database.Pool
	notificationDispatch *notificationservices.NotificationDispatch
}

func NewService(pool *database.Pool, notificationDispatch *notificationservices.NotificationDispatch) *IncidentService {
	return &IncidentService{pool: pool, notificationDispatch: notificationDispatch}
}
