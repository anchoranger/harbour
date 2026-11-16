package handlers

import (
	"context"

	cargov1 "github.com/anchoranger/harbour/gen/harbour/cargo/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *CargoHandler) UpdateCargo(ctx context.Context, request *cargov1.UpdateCargoRequest) (*cargov1.UpdateCargoResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	response, err := s.service.UpdateCargo(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, cargoServiceError(err)
	}
	return response, nil
}
