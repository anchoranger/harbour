package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	cargov1 "github.com/anchoranger/harbour/gen/harbour/cargo/v1"
)

func (s *CargoService) UpdateCargo(ctx context.Context, tenantID int64, request *cargov1.UpdateCargoRequest) (*cargov1.UpdateCargoResponse, error) {
	info := request.GetInfo()
	updatedRows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)
		if info.UnitOfMeasureId != nil {
			exists, err := queries.CargoUnitOfMeasureExists(ctx, info.GetUnitOfMeasureId())
			if err != nil {
				return 0, fmt.Errorf("check cargo unit of measure: %w", err)
			}
			if !exists {
				return 0, ErrUnitOfMeasureNotFound
			}
		}

		return queries.UpdateCargo(ctx, &models.UpdateCargoParams{
			UpdateName:          info.Name != nil,
			Name:                info.GetName(),
			UpdateDescription:   info.Description != nil,
			Description:         info.GetDescription(),
			UpdateQuantity:      info.Quantity != nil,
			Quantity:            info.GetQuantity(),
			UpdateUnitOfMeasure: info.UnitOfMeasureId != nil,
			UnitOfMeasureID:     info.GetUnitOfMeasureId(),
			UpdateUnitHeight:    info.UnitHeightM != nil,
			UnitHeightM:         info.GetUnitHeightM(),
			UpdateUnitWidth:     info.UnitWidthM != nil,
			UnitWidthM:          info.GetUnitWidthM(),
			UpdateUnitLength:    info.UnitLengthM != nil,
			UnitLengthM:         info.GetUnitLengthM(),
			CargoID:             request.GetCargoId(),
		})
	})
	if err != nil {
		return nil, err
	}
	if updatedRows == 0 {
		return nil, ErrCargoNotFound
	}
	return &cargov1.UpdateCargoResponse{}, nil
}
