package services

import (
	"context"
	"fmt"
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
	allUsers *notificationv1.AllUsersNotificationRecipient,
) ([]resolvedRecipient, error) {
	userImportance := make(map[int64]bool)
	roleImportance := make(map[int64]bool)
	userIDs := make([]int64, 0, len(recipients))
	roleIDs := make([]int64, 0, len(recipients))

	for _, recipient := range recipients {
		switch target := recipient.GetTarget().(type) {
		case *notificationv1.NotificationRecipient_UserId:
			if _, exists := userImportance[target.UserId]; !exists {
				userIDs = append(userIDs, target.UserId)
			}
			userImportance[target.UserId] = userImportance[target.UserId] || recipient.GetIsImportant()
		case *notificationv1.NotificationRecipient_RoleId:
			if _, exists := roleImportance[target.RoleId]; !exists {
				roleIDs = append(roleIDs, target.RoleId)
			}
			roleImportance[target.RoleId] = roleImportance[target.RoleId] || recipient.GetIsImportant()
		default:
			return nil, ErrRecipientNotFound
		}
	}

	rows, err := queries.ResolveNotificationRecipients(ctx, &models.ResolveNotificationRecipientsParams{
		UserIds:  userIDs,
		RoleIds:  roleIDs,
		AllUsers: allUsers != nil,
	})
	if err != nil {
		return nil, fmt.Errorf("resolve notification recipients: %w", err)
	}

	resolved := make(map[int64]resolvedRecipient, len(rows))
	for _, row := range rows {
		isImportant := allUsers != nil && allUsers.GetIsImportant()
		isImportant = isImportant || userImportance[row.UserID]
		for _, roleID := range row.RoleIds {
			isImportant = isImportant || roleImportance[roleID]
		}
		resolved[row.UserID] = resolvedRecipient{
			userID:      row.UserID,
			isImportant: isImportant,
		}
	}

	if len(resolved) == 0 {
		return nil, ErrRecipientNotFound
	}

	result := make([]resolvedRecipient, 0, len(rows))
	for _, row := range rows {
		result = append(result, resolved[row.UserID])
	}
	return result, nil
}
