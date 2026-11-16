package services

import (
	"fmt"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func cargoFromValues(
	id int64,
	name string,
	description string,
	quantity float64,
	unitOfMeasureID int64,
	unitOfMeasureAbbreviation string,
	unitOfMeasureDescription string,
	unitHeightM float64,
	unitWidthM float64,
	unitLengthM float64,
) *typesv1.Cargo {
	return &typesv1.Cargo{
		Id:          id,
		Name:        name,
		Description: description,
		Quantity:    quantity,
		UnitOfMeasure: &typesv1.UnitOfMeasure{
			Id:           unitOfMeasureID,
			Abbreviation: unitOfMeasureAbbreviation,
			Description:  unitOfMeasureDescription,
		},
		UnitHeightM: unitHeightM,
		UnitWidthM:  unitWidthM,
		UnitLengthM: unitLengthM,
	}
}

func cargoFromListRow(row *models.ListCargosRow) *typesv1.Cargo {
	return cargoFromValues(
		row.ID, row.Name, row.Description, row.Quantity,
		row.UnitOfMeasureID, row.UnitOfMeasureAbbreviation, row.UnitOfMeasureDescription,
		row.UnitHeightM, row.UnitWidthM, row.UnitLengthM,
	)
}

func cargoFromGetRow(row *models.GetCargoRow) *typesv1.Cargo {
	return cargoFromValues(
		row.ID, row.Name, row.Description, row.Quantity,
		row.UnitOfMeasureID, row.UnitOfMeasureAbbreviation, row.UnitOfMeasureDescription,
		row.UnitHeightM, row.UnitWidthM, row.UnitLengthM,
	)
}

func cargoContainerFromRow(row *models.ListCargoContainersRow) *typesv1.CargoContainer {
	return &typesv1.CargoContainer{
		Id:  row.ID,
		Cin: row.Cin,
		Size: &typesv1.ContainerStandardizedSize{
			Id:       row.SizeID,
			WidthFt:  row.WidthFt,
			LengthFt: row.LengthFt,
			HeightFt: row.HeightFt,
		},
	}
}

func cargoMovementStageFromDatabase(value string) (typesv1.CargoMovementStage, error) {
	switch value {
	case "registered":
		return typesv1.CargoMovementStage_CARGO_MOVEMENT_STAGE_REGISTERED, nil
	case "onloading":
		return typesv1.CargoMovementStage_CARGO_MOVEMENT_STAGE_ONLOADING, nil
	case "unloading":
		return typesv1.CargoMovementStage_CARGO_MOVEMENT_STAGE_UNLOADING, nil
	default:
		return typesv1.CargoMovementStage_CARGO_MOVEMENT_STAGE_UNSPECIFIED,
			fmt.Errorf("%w: %q", ErrInvalidMovementStage, value)
	}
}

func cargoMovementStageToDatabase(value typesv1.CargoMovementStage) (string, error) {
	switch value {
	case typesv1.CargoMovementStage_CARGO_MOVEMENT_STAGE_REGISTERED:
		return "registered", nil
	case typesv1.CargoMovementStage_CARGO_MOVEMENT_STAGE_ONLOADING:
		return "onloading", nil
	case typesv1.CargoMovementStage_CARGO_MOVEMENT_STAGE_UNLOADING:
		return "unloading", nil
	default:
		return "", ErrInvalidMovementStage
	}
}

func shippingMovementTypeFromDatabase(value string) (typesv1.ShippingMovementType, error) {
	switch value {
	case "onloading":
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING, nil
	case "unloading":
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING, nil
	default:
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNSPECIFIED,
			fmt.Errorf("%w: %q", ErrInvalidMovementStage, value)
	}
}

func latestMovement(movements []*shippingmovementv1.ShippingMovementSummary) *shippingmovementv1.ShippingMovementSummary {
	if len(movements) == 0 {
		return nil
	}
	return movements[0]
}
