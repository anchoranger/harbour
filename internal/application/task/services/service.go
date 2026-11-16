package services

import (
	notificationservices "github.com/anchoranger/harbour/internal/application/notification/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type TaskService struct {
	pool                 *database.Pool
	notificationDispatch *notificationservices.NotificationDispatch
}

func NewService(pool *database.Pool, notificationDispatch *notificationservices.NotificationDispatch) *TaskService {
	return &TaskService{pool: pool, notificationDispatch: notificationDispatch}
}
