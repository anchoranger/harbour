package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	cargov1 "github.com/anchoranger/harbour/gen/harbour/cargo/v1"
)

func (s *CargoService) GetCargo(ctx context.Context, tenantID int64, request *cargov1.GetCargoRequest) (*cargov1.GetCargoResponse, error) {
	details, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*cargov1.CargoDetails, error) {
		queries := models.New(tx)
		row, err := queries.GetCargo(ctx, request.GetCargoId())
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCargoNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get cargo: %w", err)
		}

		containers, err := listCargoContainers(ctx, queries, row.ID)
		if err != nil {
			return nil, err
		}
		movements, err := listShippingMovements(ctx, queries, row.ID)
		if err != nil {
			return nil, err
		}
		shippingList, err := getLatestShippingList(ctx, queries, row.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			shippingList = nil
		} else if err != nil {
			return nil, fmt.Errorf("get cargo shipping list: %w", err)
		}

		return &cargov1.CargoDetails{
			Cargo:             cargoFromGetRow(row),
			Containers:        containers,
			ShippingList:      shippingList,
			ShippingMovements: movements,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return &cargov1.GetCargoResponse{Details: details}, nil
}
