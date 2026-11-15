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
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		queries := models.New(tx)

		_, err := queries.GetNotificationSummary(ctx, request.GetNotificationId())
		if errors.Is(err, pgx.ErrNoRows) {
			return struct{}{}, ErrNotificationNotFound
		}
		if err != nil {
			return struct{}{}, fmt.Errorf("get notification: %w", err)
		}

		recipients, err := resolveRecipients(ctx, queries, request.GetRecipients())
		if err != nil {
			return struct{}{}, err
		}
		userIDs := make([]int64, 0, len(recipients))
		for _, recipient := range recipients {
			userIDs = append(userIDs, recipient.userID)
		}
		existingUsers, err := queries.CountExistingUsers(ctx, userIDs)
		if err != nil {
			return struct{}{}, fmt.Errorf("check notification recipients: %w", err)
		}
		if existingUsers != int64(len(recipients)) {
			return struct{}{}, ErrRecipientNotFound
		}

		for _, recipient := range recipients {
			if err := queries.CreateNotificationDispatch(ctx, &models.CreateNotificationDispatchParams{
				NotificationID: request.GetNotificationId(),
				UserID:         recipient.userID,
				IsImportant:    recipient.isImportant,
			}); err != nil {
				return struct{}{}, fmt.Errorf("create notification dispatch: %w", err)
			}
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}
	return &notificationv1.DispatchNotificationResponse{}, nil
}
