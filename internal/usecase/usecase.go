package usecase

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/rinatkh/classroom13/internal/task"
)

const maxActiveTasks = 20

// UseCase выполняет бизнес-сценарии task.Task API.
// HTTP, JSON и конкретное хранилище остаются за пределами этого пакета.
type UseCase struct {
	repository Repository
	// Защищает последовательность CountActive → Create/Update в одном процессе.
	// Mutex самого repository защищает map, но не составное business decision.
	changeMu sync.Mutex
}

// New получает зависимость снаружи. Это базовая dependency injection.
func New(repository Repository) *UseCase {
	return &UseCase{repository: repository}
}

// Create применяет бизнес-правила, затем просит Repository сохранить task.Task.
func (uc *UseCase) Create(ctx context.Context, userID int64, input task.CreateInput) (task.Task, error) {
	if userID <= 0 {
		return task.Task{}, task.ErrForbidden
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return task.Task{}, task.ErrEmptyTitle
	}

	uc.changeMu.Lock()
	defer uc.changeMu.Unlock()
	if err := uc.ensureActiveSlot(ctx, userID); err != nil {
		return task.Task{}, err
	}

	created, err := uc.repository.Create(ctx, userID, task.CreateInput{Title: title})
	if err != nil {
		return task.Task{}, fmt.Errorf("создать задачу: %w", err)
	}
	return created, nil
}

func (uc *UseCase) Get(ctx context.Context, userID, id int64) (task.Task, error) {
	if userID <= 0 {
		return task.Task{}, task.ErrForbidden
	}
	result, err := uc.repository.Get(ctx, id)
	if err != nil {
		return task.Task{}, fmt.Errorf("получить задачу: %w", err)
	}
	if result.OwnerID != userID {
		return task.Task{}, task.ErrForbidden
	}
	return result, nil
}

func (uc *UseCase) List(ctx context.Context, userID int64) ([]task.Task, error) {
	if userID <= 0 {
		return nil, task.ErrForbidden
	}
	result, err := uc.repository.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("получить список задач: %w", err)
	}
	return result, nil
}

// Update показывает настоящую роль UseCase: одно HTTP-действие требует
// сначала прочитать текущее состояние, проверить правила и только затем писать.
func (uc *UseCase) Update(
	ctx context.Context,
	userID, id int64,
	input task.UpdateInput,
) (task.Task, error) {
	if input.Title == nil && input.Done == nil {
		return task.Task{}, task.ErrNoChanges
	}
	uc.changeMu.Lock()
	defer uc.changeMu.Unlock()

	current, err := uc.Get(ctx, userID, id)
	if err != nil {
		return task.Task{}, fmt.Errorf("получить задачу перед изменением: %w", err)
	}

	if input.Title != nil {
		trimmed := strings.TrimSpace(*input.Title)
		if trimmed == "" {
			return task.Task{}, task.ErrEmptyTitle
		}
		input.Title = &trimmed
	}

	if input.Done != nil && *input.Done {
		if err := current.ValidateCompletion(); err != nil {
			return task.Task{}, err
		}
	}
	if input.Done != nil && !*input.Done && current.Done {
		if err := uc.ensureActiveSlot(ctx, userID); err != nil {
			return task.Task{}, err
		}
	}

	updated, err := uc.repository.Update(ctx, id, input)
	if err != nil {
		return task.Task{}, fmt.Errorf("изменить задачу: %w", err)
	}
	return updated, nil
}

func (uc *UseCase) Delete(ctx context.Context, userID, id int64) error {
	if _, err := uc.Get(ctx, userID, id); err != nil {
		return err
	}
	if err := uc.repository.Delete(ctx, id); err != nil {
		return fmt.Errorf("удалить задачу: %w", err)
	}
	return nil
}

func (uc *UseCase) ensureActiveSlot(ctx context.Context, userID int64) error {
	count, err := uc.repository.CountActive(ctx, userID)
	if err != nil {
		return fmt.Errorf("посчитать активные задачи: %w", err)
	}
	if count >= maxActiveTasks {
		return task.ErrActiveLimit
	}
	return nil
}
