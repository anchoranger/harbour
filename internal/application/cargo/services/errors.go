package services

import "errors"

var (
	ErrCargoNotFound         = errors.New("cargo not found")
	ErrUnitOfMeasureNotFound = errors.New("unit of measure does not exist")
	ErrInvalidMovementStage  = errors.New("invalid cargo movement stage")
)
