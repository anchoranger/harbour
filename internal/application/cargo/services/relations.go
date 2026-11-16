package services

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func listCargoCompanies(ctx context.Context, queries *models.Queries, cargoID int64) ([]*typesv1.CompanyReference, error) {
	rows, err := queries.ListCargoCompanies(ctx, cargoID)
	if err != nil {
		return nil, fmt.Errorf("list cargo companies: %w", err)
	}
	result := make([]*typesv1.CompanyReference, 0, len(rows))
	for _, row := range rows {
		result = append(result, &typesv1.CompanyReference{Id: row.ID, Name: row.Name})
	}
	return result, nil
}

func listCargoContainers(ctx context.Context, queries *models.Queries, cargoID int64) ([]*typesv1.CargoContainer, error) {
	rows, err := queries.ListCargoContainers(ctx, cargoID)
	if err != nil {
		return nil, fmt.Errorf("list cargo containers: %w", err)
	}
	result := make([]*typesv1.CargoContainer, 0, len(rows))
	for _, row := range rows {
		result = append(result, cargoContainerFromRow(row))
	}
	return result, nil
}

func listShippingMovements(ctx context.Context, queries *models.Queries, cargoID int64) ([]*shippingmovementv1.ShippingMovementSummary, error) {
	rows, err := queries.ListCargoShippingMovements(ctx, cargoID)
	if err != nil {
		return nil, fmt.Errorf("list cargo shipping movements: %w", err)
	}

	result := make([]*shippingmovementv1.ShippingMovementSummary, 0, len(rows))
	for _, row := range rows {
		movementType, err := shippingMovementTypeFromDatabase(row.MovementType)
		if err != nil {
			return nil, err
		}

		items := make([]*typesv1.CargoReference, 0)
		if row.MovementType == "onloading" {
			itemRows, err := queries.ListOnloadingMovementCargoReferences(ctx, row.MovementID)
			if err != nil {
				return nil, fmt.Errorf("list onloading cargo: %w", err)
			}
			for _, item := range itemRows {
				items = append(items, &typesv1.CargoReference{Id: item.ID, Name: item.Name})
			}
		} else {
			itemRows, err := queries.ListUnloadingMovementCargoReferences(ctx, row.MovementID)
			if err != nil {
				return nil, fmt.Errorf("list unloading cargo: %w", err)
			}
			for _, item := range itemRows {
				items = append(items, &typesv1.CargoReference{Id: item.ID, Name: item.Name})
			}
		}

		createdAt := timestamppb.New(row.CreatedAt)
		if err := createdAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("shipping movement %d has invalid created time: %w", row.MovementID, err)
		}
		result = append(result, &shippingmovementv1.ShippingMovementSummary{
			ShippingMovement: &typesv1.ShippingMovement{
				Id:              row.MovementID,
				MovementType:    movementType,
				ShippingLabelId: row.ShippingLabelID,
				Vessel:          &typesv1.VesselReference{Id: row.VesselID, Name: row.VesselName},
				Remarks:         row.Remarks,
				CreatedAt:       createdAt,
			},
			Items:         items,
			EvidenceCount: uint32(row.EvidenceCount),
		})
	}
	return result, nil
}

func getLatestShippingList(ctx context.Context, queries *models.Queries, cargoID int64) (*shippinglistv1.ShippingListSummary, error) {
	row, err := queries.GetLatestCargoShippingList(ctx, cargoID)
	if err != nil {
		return nil, err
	}
	routes, err := queries.ListShippingListRoutes(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("list shipping routes: %w", err)
	}
	cargos, err := queries.ListShippingListCargoReferences(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("list shipping list cargo: %w", err)
	}

	createdAt := timestamppb.New(row.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("shipping list %d has invalid created time: %w", row.ID, err)
	}
	protoRoutes := make([]*typesv1.ShippingRoute, 0, len(routes))
	for _, route := range routes {
		protoRoutes = append(protoRoutes, &typesv1.ShippingRoute{
			OrderNo:  route.OrderNo,
			Address:  &typesv1.AddressReference{Id: route.AddressID, FormattedAddress: route.FormattedAddress},
			Callsign: route.Callsign,
		})
	}
	protoCargos := make([]*typesv1.CargoReference, 0, len(cargos))
	for _, cargo := range cargos {
		protoCargos = append(protoCargos, &typesv1.CargoReference{Id: cargo.ID, Name: cargo.Name})
	}

	return &shippinglistv1.ShippingListSummary{
		Info: &typesv1.ShippingList{
			Id:              row.ID,
			Port:            &typesv1.LocationReference{Id: row.PortID, Name: row.PortName},
			Company:         &typesv1.CompanyReference{Id: row.CompanyID, Name: row.CompanyName},
			ShippingCompany: &typesv1.CompanyReference{Id: row.ShippingCompanyID, Name: row.ShippingCompanyName},
			Remarks:         row.Remarks,
			CreatedAt:       createdAt,
			Routes:          protoRoutes,
		},
		Cargos:        protoCargos,
		EvidenceCount: uint32(row.EvidenceCount),
	}, nil
}
