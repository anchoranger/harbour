package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	cargov1 "github.com/anchoranger/harbour/gen/harbour/cargo/v1"
)

func (s *CargoService) CreateCargo(ctx context.Context, tenantID int64, request *cargov1.CreateCargoRequest) (*cargov1.CreateCargoResponse, error) {
	info := request.GetInfo()
	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)
		exists, err := queries.CargoUnitOfMeasureExists(ctx, info.GetUnitOfMeasureId())
		if err != nil {
			return 0, fmt.Errorf("check cargo unit of measure: %w", err)
		}
		if !exists {
			return 0, ErrUnitOfMeasureNotFound
		}
		cargoID, err := queries.CreateCargo(ctx, &models.CreateCargoParams{
			Name:            info.GetName(),
			Description:     info.GetDescription(),
			Quantity:        info.GetQuantity(),
			UnitOfMeasureID: info.GetUnitOfMeasureId(),
			UnitHeightM:     info.GetUnitHeightM(),
			UnitWidthM:      info.GetUnitWidthM(),
			UnitLengthM:     info.GetUnitLengthM(),
		})
		if err != nil {
			return 0, fmt.Errorf("create cargo: %w", err)
		}
		return cargoID, nil
	})
	if err != nil {
		return nil, err
	}
	return &cargov1.CreateCargoResponse{CreatedId: createdID}, nil
}
