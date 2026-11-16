package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	cargov1 "github.com/anchoranger/harbour/gen/harbour/cargo/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *CargoService) ListCargos(ctx context.Context, tenantID int64, request *cargov1.ListCargosRequest) (*cargov1.ListCargosResponse, error) {
	currentPage := request.Pagination.Page
	pageSize := request.Pagination.PageSize

	var latestStage *string
	if request.LatestStage != nil {
		value, err := cargoMovementStageToDatabase(request.GetLatestStage())
		if err != nil {
			return nil, err
		}
		latestStage = &value
	}

	var (
		totalCount int64
		totalPage  uint32
		results    []*cargov1.CargoSummary
	)
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		queries := models.New(tx)
		filters := &models.CountCargosParams{
			UnitOfMeasureID: request.UnitOfMeasureId,
			CompanyID:       request.CompanyId,
			VesselID:        request.VesselId,
			ContainerID:     request.ContainerId,
			LatestStage:     latestStage,
			SearchQuery:     request.GetQuery(),
		}
		var err error
		totalCount, err = queries.CountCargos(ctx, filters)
		if err != nil {
			return struct{}{}, fmt.Errorf("count cargos: %w", err)
		}
		if totalCount > 0 {
			totalPage = uint32((uint64(totalCount) + uint64(pageSize) - 1) / uint64(pageSize))
			currentPage = min(currentPage, totalPage)
		}

		rows, err := queries.ListCargos(ctx, &models.ListCargosParams{
			UnitOfMeasureID: filters.UnitOfMeasureID,
			CompanyID:       filters.CompanyID,
			VesselID:        filters.VesselID,
			ContainerID:     filters.ContainerID,
			LatestStage:     filters.LatestStage,
			SearchQuery:     filters.SearchQuery,
			ResultLimit:     int32(pageSize),
			ResultOffset:    int64(uint64(currentPage-1) * uint64(pageSize)),
		})
		if err != nil {
			return struct{}{}, fmt.Errorf("list cargos: %w", err)
		}

		results = make([]*cargov1.CargoSummary, 0, len(rows))
		for _, row := range rows {
			companies, err := listCargoCompanies(ctx, queries, row.ID)
			if err != nil {
				return struct{}{}, err
			}
			containers, err := listCargoContainers(ctx, queries, row.ID)
			if err != nil {
				return struct{}{}, err
			}
			movements, err := listShippingMovements(ctx, queries, row.ID)
			if err != nil {
				return struct{}{}, err
			}
			stage, err := cargoMovementStageFromDatabase(row.LatestStage)
			if err != nil {
				return struct{}{}, err
			}
			results = append(results, &cargov1.CargoSummary{
				Cargo:          cargoFromListRow(row),
				Companies:      companies,
				Containers:     containers,
				LatestStage:    stage,
				LatestMovement: latestMovement(movements),
			})
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}

	return &cargov1.ListCargosResponse{
		Cargos: results,
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(results)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(totalCount),
		},
	}, nil
}
