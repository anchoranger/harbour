package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
)

func (s *IncidentService) UpdateIncident(ctx context.Context, tenantID, userID int64, request *incidentv1.UpdateIncidentRequest) (*incidentv1.UpdateIncidentResponse, error) {
	info := request.GetInfo()

	updatedRows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		current, err := queries.GetIncidentForUpdate(ctx, request.GetId())
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrIncidentNotFound
		}
		if err != nil {
			return 0, fmt.Errorf("get incident for update: %w", err)
		}

		portID := current.PortID
		if info.PortId != nil {
			portID = info.GetPortId()
		}

		berthID := current.BerthID
		wharfID := current.WharfID
		terminalID := current.TerminalID
		switch location := info.GetSpecificLocationUpdate().(type) {
		case *incidentv1.UpdateIncident_BerthId:
			berthID = &location.BerthId
			wharfID = nil
			terminalID = nil
		case *incidentv1.UpdateIncident_WharfId:
			berthID = nil
			wharfID = &location.WharfId
			terminalID = nil
		case *incidentv1.UpdateIncident_TerminalId:
			berthID = nil
			wharfID = nil
			terminalID = &location.TerminalId
		case *incidentv1.UpdateIncident_ClearSpecificLocation:
			berthID = nil
			wharfID = nil
			terminalID = nil
		}

		belongsToPort, err := queries.IncidentLocationBelongsToPort(ctx, &models.IncidentLocationBelongsToPortParams{
			PortID:     portID,
			BerthID:    berthID,
			WharfID:    wharfID,
			TerminalID: terminalID,
		})
		if err != nil {
			return 0, fmt.Errorf("check incident location: %w", err)
		}
		if !belongsToPort {
			return 0, ErrInvalidLocation
		}

		updatedRows, err := queries.UpdateIncident(ctx, &models.UpdateIncidentParams{
			UpdateDescription: info.Description != nil,
			Description:       info.GetDescription(),
			PortID:            portID,
			BerthID:           berthID,
			WharfID:           wharfID,
			TerminalID:        terminalID,
			IncidentID:        request.GetId(),
		})
		if err != nil || updatedRows == 0 {
			return updatedRows, err
		}

		if err := s.notificationDispatch.Create(
			ctx,
			queries,
			userID,
			fmt.Sprintf("Incident INC-%d updated", request.GetId()),
			"An incident you reported has been updated.",
			current.CreatedBy,
		); err != nil {
			return 0, err
		}
		return updatedRows, nil
	})
	if err != nil {
		return nil, err
	}
	if updatedRows == 0 {
		return nil, ErrIncidentNotFound
	}
	return &incidentv1.UpdateIncidentResponse{}, nil
}
