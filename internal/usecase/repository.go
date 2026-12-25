package usecase

import (
	"context"

	"github.com/rinatkh/classroom13/internal/task"
)

// Repository описывает только те операции с данными, которые нужны UseCase.
// Интерфейс находится рядом с потребителем. UseCase не знает, выполняются ли
// операции через память или тестовый мок.
type Repository interface {
	Create(ctx context.Context, ownerID int64, input task.CreateInput) (task.Task, error)
	Get(ctx context.Context, id int64) (task.Task, error)
	List(ctx context.Context, ownerID int64) ([]task.Task, error)
	Update(ctx context.Context, id int64, input task.UpdateInput) (task.Task, error)
	Delete(ctx context.Context, id int64) error
	CountActive(ctx context.Context, ownerID int64) (int, error)
}
