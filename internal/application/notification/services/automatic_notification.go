package services

import (
	"context"
	"fmt"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
)

// NotificationDispatch records system-triggered notifications inside the
// caller's existing tenant transaction.
type NotificationDispatch struct{}

func NewNotificationDispatch() *NotificationDispatch {
	return &NotificationDispatch{}
}

func (d *NotificationDispatch) Create(
	ctx context.Context,
	queries *models.Queries,
	createdBy int64,
	title string,
	content string,
	recipientIDs ...int64,
) error {
	seen := make(map[int64]struct{}, len(recipientIDs))
	for _, recipientID := range recipientIDs {
		if recipientID <= 0 || recipientID == createdBy {
			continue
		}
		seen[recipientID] = struct{}{}
	}
	if len(seen) == 0 {
		return nil
	}

	notificationID, err := queries.CreateNotification(ctx, &models.CreateNotificationParams{
		Title:     title,
		Content:   content,
		CreatedBy: createdBy,
	})
	if err != nil {
		return fmt.Errorf("create automatic notification: %w", err)
	}

	for recipientID := range seen {
		if err := queries.CreateNotificationDispatch(ctx, &models.CreateNotificationDispatchParams{
			NotificationID: notificationID,
			UserID:         recipientID,
			IsImportant:    false,
		}); err != nil {
			return fmt.Errorf("dispatch automatic notification: %w", err)
		}
	}
	return nil
}
