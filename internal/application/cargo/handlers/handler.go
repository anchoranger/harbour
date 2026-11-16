package handlers

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/gen/harbour/cargo/v1/cargov1connect"
	"github.com/anchoranger/harbour/internal/application/cargo/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type CargoHandler struct {
	cargov1connect.UnimplementedCargoServiceHandler

	logger  *otelzap.Logger
	service *services.CargoService
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *CargoHandler {
	return &CargoHandler{logger: logger, service: services.NewService(pool)}
}
