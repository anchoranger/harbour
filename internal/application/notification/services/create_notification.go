package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
)

func (s *NotificationService) CreateNotification(
	ctx context.Context,
	tenantID int64,
	createdBy int64,
	request *notificationv1.CreateNotificationRequest,
) (*notificationv1.CreateNotificationResponse, error) {
	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		recipients, err := resolveRecipients(ctx, queries, request.GetRecipients())
		if err != nil {
			return 0, err
		}
		userIDs := make([]int64, 0, len(recipients))
		for _, recipient := range recipients {
			userIDs = append(userIDs, recipient.userID)
		}
		existingUsers, err := queries.CountExistingUsers(ctx, userIDs)
		if err != nil {
			return 0, fmt.Errorf("check notification recipients: %w", err)
		}
		if existingUsers != int64(len(recipients)) {
			return 0, ErrRecipientNotFound
		}

		notificationID, err := queries.CreateNotification(ctx, &models.CreateNotificationParams{
			Title:     request.GetTitle(),
			Content:   request.GetContent(),
			CreatedBy: createdBy,
		})
		if err != nil {
			return 0, fmt.Errorf("create notification: %w", err)
		}

		for _, recipient := range recipients {
			if err := queries.CreateNotificationDispatch(ctx, &models.CreateNotificationDispatchParams{
				NotificationID: notificationID,
				UserID:         recipient.userID,
				IsImportant:    recipient.isImportant,
			}); err != nil {
				return 0, fmt.Errorf("create notification dispatch: %w", err)
			}
		}
		return notificationID, nil
	})
	if err != nil {
		return nil, err
	}
	return &notificationv1.CreateNotificationResponse{CreatedId: createdID}, nil
}
