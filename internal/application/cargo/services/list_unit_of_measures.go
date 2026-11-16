package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	cargov1 "github.com/anchoranger/harbour/gen/harbour/cargo/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *CargoService) ListUnitOfMeasures(ctx context.Context, tenantID int64) (*cargov1.ListUnitOfMeasuresResponse, error) {
	units, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*typesv1.UnitOfMeasure, error) {
		rows, err := models.New(tx).ListUnitOfMeasures(ctx)
		if err != nil {
			return nil, fmt.Errorf("list units of measure: %w", err)
		}
		result := make([]*typesv1.UnitOfMeasure, 0, len(rows))
		for _, row := range rows {
			result = append(result, &typesv1.UnitOfMeasure{
				Id:           row.ID,
				Abbreviation: row.Abbreviation,
				Description:  row.Description,
			})
		}
		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return &cargov1.ListUnitOfMeasuresResponse{UnitOfMeasures: units}, nil
}
