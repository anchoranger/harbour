package handlers

import (
	"errors"

	"connectrpc.com/connect/v2"

	"github.com/anchoranger/harbour/internal/application/cargo/services"
	"github.com/anchoranger/harbour/internal/application/common"
)

func cargoServiceError(err error) error {
	switch {
	case errors.Is(err, services.ErrCargoNotFound):
		return connect.NewError(connect.CodeNotFound, err.Error())
	case errors.Is(err, services.ErrUnitOfMeasureNotFound),
		errors.Is(err, services.ErrInvalidMovementStage):
		return connect.NewError(connect.CodeInvalidArgument, err.Error())
	default:
		return common.ErrInternal
	}
}
