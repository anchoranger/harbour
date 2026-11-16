package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
)

func (s *NotificationService) DispatchNotification(
	ctx context.Context,
	tenantID int64,
	request *notificationv1.DispatchNotificationRequest,
) (*notificationv1.DispatchNotificationResponse, error) {
	return s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*notificationv1.DispatchNotificationResponse, error) {
		queries := models.New(tx)

		_, err := queries.GetNotificationSummary(ctx, request.GetNotificationId())
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotificationNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get notification: %w", err)
		}

		recipients, err := resolveRecipients(ctx, queries, request.GetRecipients(), request.GetAllUsers())
		if err != nil {
			return nil, err
		}

		for _, recipient := range recipients {
			if err := queries.CreateNotificationDispatch(ctx, &models.CreateNotificationDispatchParams{
				NotificationID: request.GetNotificationId(),
				UserID:         recipient.userID,
				IsImportant:    recipient.isImportant,
			}); err != nil {
				return nil, fmt.Errorf("create notification dispatch: %w", err)
			}
		}
		return &notificationv1.DispatchNotificationResponse{}, nil
	})
}
