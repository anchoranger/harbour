package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func notificationFromValues(
	id int64,
	title string,
	content string,
	createdBy int64,
	createdByUsername string,
	createdAt time.Time,
) (*typesv1.Notification, error) {
	createdAtTimestamp := timestamppb.New(createdAt)
	if err := createdAtTimestamp.CheckValid(); err != nil {
		return nil, fmt.Errorf("notification %d has an invalid created time: %w", id, err)
	}

	return &typesv1.Notification{
		Id:      id,
		Title:   title,
		Content: content,
		CreatedBy: &typesv1.UserReference{
			Id:       createdBy,
			Username: createdByUsername,
		},
		CreatedAt: createdAtTimestamp,
	}, nil
}

func optionalTimestamp(value *time.Time) (*timestamppb.Timestamp, error) {
	if value == nil {
		return nil, nil
	}

	timestamp := timestamppb.New(*value)
	if err := timestamp.CheckValid(); err != nil {
		return nil, err
	}
	return timestamp, nil
}

type resolvedRecipient struct {
	userID      int64
	isImportant bool
}

func resolveRecipients(
	ctx context.Context,
	queries *models.Queries,
	recipients []*notificationv1.NotificationRecipient,
) ([]resolvedRecipient, error) {
	resolved := make(map[int64]bool)

	for _, recipient := range recipients {
		var userIDs []int64
		switch target := recipient.GetTarget().(type) {
		case *notificationv1.NotificationRecipient_UserId:
			userIDs = []int64{target.UserId}
		case *notificationv1.NotificationRecipient_RoleId:
			exists, err := queries.NotificationRecipientRoleExists(ctx, target.RoleId)
			if err != nil {
				return nil, fmt.Errorf("check notification recipient role: %w", err)
			}
			if !exists {
				return nil, ErrRecipientNotFound
			}
			userIDs, err = queries.ListNotificationUserIDsByRole(ctx, target.RoleId)
			if err != nil {
				return nil, fmt.Errorf("list notification users by role: %w", err)
			}
		case *notificationv1.NotificationRecipient_AllUsers:
			var err error
			userIDs, err = queries.ListAllNotificationUserIDs(ctx)
			if err != nil {
				return nil, fmt.Errorf("list all notification users: %w", err)
			}
		default:
			return nil, ErrRecipientNotFound
		}

		for _, userID := range userIDs {
			resolved[userID] = resolved[userID] || recipient.GetIsImportant()
		}
	}

	if len(resolved) == 0 {
		return nil, ErrRecipientNotFound
	}

	userIDs := make([]int64, 0, len(resolved))
	for userID := range resolved {
		userIDs = append(userIDs, userID)
	}
	sort.Slice(userIDs, func(i, j int) bool { return userIDs[i] < userIDs[j] })

	result := make([]resolvedRecipient, 0, len(userIDs))
	for _, userID := range userIDs {
		result = append(result, resolvedRecipient{
			userID:      userID,
			isImportant: resolved[userID],
		})
	}
	return result, nil
}
