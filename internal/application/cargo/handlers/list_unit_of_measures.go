package handlers

import (
	"context"

	cargov1 "github.com/anchoranger/harbour/gen/harbour/cargo/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *CargoHandler) ListUnitOfMeasures(ctx context.Context, _ *cargov1.ListUnitOfMeasuresRequest) (*cargov1.ListUnitOfMeasuresResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	response, err := s.service.ListUnitOfMeasures(ctx, userContext.TenantId)
	if err != nil {
		return nil, cargoServiceError(err)
	}
	return response, nil
}
