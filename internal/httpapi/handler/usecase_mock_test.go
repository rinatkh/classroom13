package handler_test

import (
	"context"

	"github.com/rinatkh/classroom13/internal/httpapi/handler"
	"github.com/rinatkh/classroom13/internal/task"
)

var _ handler.TaskUseCase = (*useCaseMock)(nil)

type useCaseMock struct {
	createFn func(context.Context, int64, task.CreateInput) (task.Task, error)
	getFn    func(context.Context, int64, int64) (task.Task, error)
	listFn   func(context.Context, int64) ([]task.Task, error)
	updateFn func(context.Context, int64, int64, task.UpdateInput) (task.Task, error)
	deleteFn func(context.Context, int64, int64) error
}

func (f *useCaseMock) Create(ctx context.Context, userID int64, input task.CreateInput) (task.Task, error) {
	return f.createFn(ctx, userID, input)
}
func (f *useCaseMock) Get(ctx context.Context, userID, id int64) (task.Task, error) {
	return f.getFn(ctx, userID, id)
}
func (f *useCaseMock) List(ctx context.Context, userID int64) ([]task.Task, error) {
	return f.listFn(ctx, userID)
}
func (f *useCaseMock) Update(
	ctx context.Context,
	userID, id int64,
	input task.UpdateInput,
) (task.Task, error) {
	return f.updateFn(ctx, userID, id, input)
}
func (f *useCaseMock) Delete(ctx context.Context, userID, id int64) error {
	return f.deleteFn(ctx, userID, id)
}
