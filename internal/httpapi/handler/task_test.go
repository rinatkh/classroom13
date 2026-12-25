package handler_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rinatkh/classroom13/internal/task"
)

func TestCreateInvalidJSONReturns400(t *testing.T) {
	useCase := &useCaseMock{
		createFn: func(context.Context, int64, task.CreateInput) (task.Task, error) {
			t.Fatal("use case не должен вызываться для сломанного JSON")
			return task.Task{}, nil
		},
	}
	request := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":`))
	response := httptest.NewRecorder()

	newRouter(useCase).ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400", response.Code)
	}
}

func TestCreateBusinessValidationReturns400(t *testing.T) {
	useCase := &useCaseMock{
		createFn: func(context.Context, int64, task.CreateInput) (task.Task, error) {
			return task.Task{}, task.ErrEmptyTitle
		},
	}
	request := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"title":" "}`))
	response := httptest.NewRecorder()

	newRouter(useCase).ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400", response.Code)
	}
}

func TestGetNotFoundReturns404(t *testing.T) {
	useCase := &useCaseMock{
		getFn: func(context.Context, int64, int64) (task.Task, error) {
			return task.Task{}, task.ErrNotFound
		},
	}
	request := httptest.NewRequest(http.MethodGet, "/tasks/99", nil)
	response := httptest.NewRecorder()

	newRouter(useCase).ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status=%d, want 404", response.Code)
	}
}

func TestUpdateConflictReturns409(t *testing.T) {
	useCase := &useCaseMock{
		updateFn: func(context.Context, int64, int64, task.UpdateInput) (task.Task, error) {
			return task.Task{}, task.ErrAlreadyComplete
		},
	}
	request := httptest.NewRequest(
		http.MethodPatch,
		"/tasks/1",
		strings.NewReader(`{"done":true}`),
	)
	response := httptest.NewRecorder()

	newRouter(useCase).ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("status=%d, want 409", response.Code)
	}
}

func TestCreateSuccessReturns201AndPublicDTO(t *testing.T) {
	createdAt := time.Date(2026, time.September, 22, 12, 0, 0, 0, time.UTC)
	useCase := &useCaseMock{
		createFn: func(_ context.Context, userID int64, input task.CreateInput) (task.Task, error) {
			return task.Task{
				ID:        42,
				Title:     input.Title,
				CreatedAt: createdAt,
				UpdatedAt: createdAt.Add(time.Hour),
			}, nil
		},
	}
	request := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(`{"title":"Learn architecture"}`),
	)
	response := httptest.NewRecorder()

	newRouter(useCase).ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status=%d, want 201", response.Code)
	}
	if location := response.Header().Get("Location"); location != "/tasks/42" {
		t.Fatalf("Location=%q", location)
	}
	if strings.Contains(response.Body.String(), "updated_at") {
		t.Fatalf("internal UpdatedAt leaked to DTO: %s", response.Body.String())
	}
}

func TestUnexpectedErrorReturnsNeutral500(t *testing.T) {
	useCase := &useCaseMock{
		createFn: func(context.Context, int64, task.CreateInput) (task.Task, error) {
			return task.Task{}, errors.New("password=secret schema=private")
		},
	}
	request := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(`{"title":"Task"}`),
	)
	response := httptest.NewRecorder()

	newRouter(useCase).ServeHTTP(response, request)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d, want 500", response.Code)
	}
	if strings.Contains(response.Body.String(), "secret") {
		t.Fatalf("internal error leaked: %s", response.Body.String())
	}
}
