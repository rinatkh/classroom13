package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/rinatkh/classroom13/internal/task"
)

func TestUseCaseCreateRejectsEmptyTitleWithoutRepositoryCall(t *testing.T) {
	repositoryCalled := false
	repository := &repositoryMock{
		countActiveFn: func(context.Context, int64) (int, error) {
			repositoryCalled = true
			return 0, nil
		},
	}

	_, err := New(repository).Create(context.Background(), 1, task.CreateInput{Title: "   "})
	if !errors.Is(err, task.ErrEmptyTitle) {
		t.Fatalf("error=%v, want task.ErrEmptyTitle", err)
	}
	if repositoryCalled {
		t.Fatal("repository не должен вызываться после ошибки business validation")
	}
}

func TestUseCaseCreateSuccess(t *testing.T) {
	repository := &repositoryMock{
		countActiveFn: func(context.Context, int64) (int, error) { return 3, nil },
		createFn: func(_ context.Context, ownerID int64, input task.CreateInput) (task.Task, error) {
			if ownerID != 1 || input.Title != "Learn architecture" {
				t.Fatalf("title=%q", input.Title)
			}
			return task.Task{OwnerID: 1, ID: 42, Title: input.Title}, nil
		},
	}

	result, err := New(repository).Create(
		context.Background(), 1,
		task.CreateInput{Title: "  Learn architecture  "},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.ID != 42 || result.Title != "Learn architecture" {
		t.Fatalf("result=%+v", result)
	}
}

func TestUseCaseCreateWrapsRepositoryError(t *testing.T) {
	storageErr := errors.New("storage unavailable")
	repository := &repositoryMock{
		countActiveFn: func(context.Context, int64) (int, error) { return 0, nil },
		createFn: func(context.Context, int64, task.CreateInput) (task.Task, error) {
			return task.Task{}, storageErr
		},
	}

	_, err := New(repository).Create(
		context.Background(), 1,
		task.CreateInput{Title: "task.Task"},
	)
	if !errors.Is(err, storageErr) {
		t.Fatalf("error=%v, want wrapped storage error", err)
	}
}

func TestUseCaseCreateRejectsActiveLimit(t *testing.T) {
	createCalled := false
	repository := &repositoryMock{
		countActiveFn: func(context.Context, int64) (int, error) { return maxActiveTasks, nil },
		createFn: func(context.Context, int64, task.CreateInput) (task.Task, error) {
			createCalled = true
			return task.Task{}, nil
		},
	}

	_, err := New(repository).Create(
		context.Background(), 1,
		task.CreateInput{Title: "One more task"},
	)
	if !errors.Is(err, task.ErrActiveLimit) {
		t.Fatalf("error=%v, want task.ErrActiveLimit", err)
	}
	if createCalled {
		t.Fatal("Create repository не должен вызываться при превышении лимита")
	}
}

func TestUseCaseUpdateRejectsAlreadyCompleted(t *testing.T) {
	updateCalled := false
	done := true
	repository := &repositoryMock{
		getFn: func(context.Context, int64) (task.Task, error) {
			return task.Task{OwnerID: 1, ID: 7, Done: true}, nil
		},
		updateFn: func(context.Context, int64, task.UpdateInput) (task.Task, error) {
			updateCalled = true
			return task.Task{}, nil
		},
	}

	_, err := New(repository).Update(
		context.Background(), 1,
		7,
		task.UpdateInput{Done: &done},
	)
	if !errors.Is(err, task.ErrAlreadyComplete) {
		t.Fatalf("error=%v, want task.ErrAlreadyComplete", err)
	}
	if updateCalled {
		t.Fatal("Update repository не должен вызываться после business conflict")
	}
}

func TestUseCaseUpdateRejectsNoChangesWithoutRepositoryCall(t *testing.T) {
	_, err := New(&repositoryMock{}).Update(context.Background(), 1, 1, task.UpdateInput{})
	if !errors.Is(err, task.ErrNoChanges) {
		t.Fatalf("error=%v", err)
	}
}

func TestUseCaseUpdateRejectsEmptyTitleWithoutWrite(t *testing.T) {
	title := "   "
	repo := &repositoryMock{getFn: func(context.Context, int64) (task.Task, error) { return task.Task{OwnerID: 1, ID: 1}, nil }}
	_, err := New(repo).Update(context.Background(), 1, 1, task.UpdateInput{Title: &title})
	if !errors.Is(err, task.ErrEmptyTitle) {
		t.Fatalf("error=%v", err)
	}
}

func TestUseCaseUpdatePreservesPartialChangesAndFalse(t *testing.T) {
	title := "  renamed  "
	done := false
	repo := &repositoryMock{
		getFn: func(context.Context, int64) (task.Task, error) {
			return task.Task{OwnerID: 1, ID: 1, Title: "before", Done: true}, nil
		},
		countActiveFn: func(context.Context, int64) (int, error) { return 0, nil },
		updateFn: func(_ context.Context, id int64, input task.UpdateInput) (task.Task, error) {
			if id != 1 || input.Title == nil || *input.Title != "renamed" || input.Done == nil || *input.Done {
				t.Fatalf("input=%+v", input)
			}
			return task.Task{OwnerID: 1, ID: id, Title: *input.Title, Done: *input.Done}, nil
		},
	}
	result, err := New(repo).Update(context.Background(), 1, 1, task.UpdateInput{Title: &title, Done: &done})
	if err != nil || result.Done || result.Title != "renamed" {
		t.Fatalf("result=%+v, %v", result, err)
	}
}

func TestUseCaseUpdateMissingTask(t *testing.T) {
	done := true
	repo := &repositoryMock{getFn: func(context.Context, int64) (task.Task, error) { return task.Task{}, task.ErrNotFound }}
	_, err := New(repo).Update(context.Background(), 1, 999, task.UpdateInput{Done: &done})
	if !errors.Is(err, task.ErrNotFound) {
		t.Fatalf("error=%v", err)
	}
}

func TestUseCaseReopenRejectsActiveLimit(t *testing.T) {
	done := false
	repo := &repositoryMock{
		getFn:         func(context.Context, int64) (task.Task, error) { return task.Task{OwnerID: 1, ID: 1, Done: true}, nil },
		countActiveFn: func(context.Context, int64) (int, error) { return maxActiveTasks, nil },
	}
	_, err := New(repo).Update(context.Background(), 1, 1, task.UpdateInput{Done: &done})
	if !errors.Is(err, task.ErrActiveLimit) {
		t.Fatalf("error=%v", err)
	}
}

func TestUseCaseWrapsReadAndDeleteErrors(t *testing.T) {
	failure := errors.New("storage unavailable")
	repo := &repositoryMock{
		countActiveFn: func(context.Context, int64) (int, error) { return 0, failure },
		getFn:         func(context.Context, int64) (task.Task, error) { return task.Task{}, failure },
		listFn:        func(context.Context, int64) ([]task.Task, error) { return nil, failure },
		deleteFn:      func(context.Context, int64) error { return failure },
	}
	uc := New(repo)
	_, createErr := uc.Create(context.Background(), 1, task.CreateInput{Title: "task"})
	_, getErr := uc.Get(context.Background(), 1, 1)
	_, listErr := uc.List(context.Background(), 1)
	deleteErr := uc.Delete(context.Background(), 1, 1)
	for _, err := range []error{createErr, getErr, listErr, deleteErr} {
		if !errors.Is(err, failure) {
			t.Fatalf("lost storage cause: %v", err)
		}
	}
}
