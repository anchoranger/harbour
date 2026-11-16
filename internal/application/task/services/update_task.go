package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
)

func (s *TaskService) UpdateTask(ctx context.Context, tenantID, userID int64, request *taskv1.UpdateTaskRequest) (*taskv1.UpdateTaskResponse, error) {
	info := request.GetInfo()

	var startAt *time.Time
	updateStartAt := info.GetStartAtUpdate() != nil
	if value := info.GetStartAt(); value != nil {
		converted := value.AsTime()
		startAt = &converted
	}

	var endAt time.Time
	if info.GetEndAt() != nil {
		endAt = info.GetEndAt().AsTime()
	}

	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		if info.AssignedUserId != nil {
			exists, err := queries.TaskAssigneeExists(ctx, info.GetAssignedUserId())
			if err != nil {
				return 0, fmt.Errorf("check assigned user: %w", err)
			}
			if !exists {
				return 0, ErrAssignedUserNotFound
			}
		}
		if info.PortId != nil {
			exists, err := queries.TaskPortExists(ctx, info.GetPortId())
			if err != nil {
				return 0, fmt.Errorf("check task port: %w", err)
			}
			if !exists {
				return 0, ErrPortNotFound
			}
		}

		updatedTask, err := queries.UpdateTask(ctx, &models.UpdateTaskParams{
			UpdateAssignedUser: info.AssignedUserId != nil,
			AssignedUserID:     info.GetAssignedUserId(),
			UpdatePort:         info.PortId != nil,
			PortID:             info.GetPortId(),
			UpdateName:         info.Name != nil,
			Name:               info.GetName(),
			UpdateDescription:  info.Description != nil,
			Description:        info.GetDescription(),
			UpdateStartAt:      updateStartAt,
			StartAt:            startAt,
			UpdateEndAt:        info.GetEndAt() != nil,
			EndAt:              endAt,
			TaskID:             request.GetTaskId(),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrTaskNotFound
		}
		if err != nil {
			return 0, fmt.Errorf("update task: %w", err)
		}
		if err := s.notificationDispatch.Create(
			ctx,
			queries,
			userID,
			"Task updated: "+updatedTask.Name,
			fmt.Sprintf("Task TSK-%d details have been updated.", updatedTask.ID),
			updatedTask.AssignedUserID,
		); err != nil {
			return 0, err
		}
		return updatedTask.ID, nil
	})
	if err != nil {
		return nil, err
	}
	return &taskv1.UpdateTaskResponse{}, nil
}
