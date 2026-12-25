package usecase

import (
	"context"

	"github.com/rinatkh/classroom13/internal/task"
)

var _ Repository = (*repositoryMock)(nil)

type repositoryMock struct {
	createFn      func(context.Context, int64, task.CreateInput) (task.Task, error)
	getFn         func(context.Context, int64) (task.Task, error)
	listFn        func(context.Context, int64) ([]task.Task, error)
	updateFn      func(context.Context, int64, task.UpdateInput) (task.Task, error)
	deleteFn      func(context.Context, int64) error
	countActiveFn func(context.Context, int64) (int, error)
}

func (f *repositoryMock) Create(ctx context.Context, ownerID int64, input task.CreateInput) (task.Task, error) {
	return f.createFn(ctx, ownerID, input)
}

func (f *repositoryMock) Get(ctx context.Context, id int64) (task.Task, error) {
	return f.getFn(ctx, id)
}

func (f *repositoryMock) List(ctx context.Context, ownerID int64) ([]task.Task, error) {
	return f.listFn(ctx, ownerID)
}

func (f *repositoryMock) Update(
	ctx context.Context,
	id int64,
	input task.UpdateInput,
) (task.Task, error) {
	return f.updateFn(ctx, id, input)
}

func (f *repositoryMock) Delete(ctx context.Context, id int64) error {
	return f.deleteFn(ctx, id)
}

func (f *repositoryMock) CountActive(ctx context.Context, ownerID int64) (int, error) {
	return f.countActiveFn(ctx, ownerID)
}
