package handler

import (
	"context"

	"github.com/rinatkh/classroom13/internal/task"
)

// Обработчик описывает только те действия, которые вызывает сам.
type TaskUseCase interface {
	Create(ctx context.Context, userID int64, input task.CreateInput) (task.Task, error)
	Get(ctx context.Context, userID, id int64) (task.Task, error)
	List(ctx context.Context, userID int64) ([]task.Task, error)
	Update(ctx context.Context, userID, id int64, input task.UpdateInput) (task.Task, error)
	Delete(ctx context.Context, userID, id int64) error
}
