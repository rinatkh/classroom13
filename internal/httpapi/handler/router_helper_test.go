package handler_test

import (
	"net/http"

	"github.com/rinatkh/classroom13/internal/httpapi"
	"github.com/rinatkh/classroom13/internal/httpapi/handler"
	"github.com/rinatkh/classroom13/internal/httpapi/middleware"
)

func newRouter(useCase handler.TaskUseCase) http.Handler {
	router := httpapi.NewRouter(handler.NewAuthHandler(nil), handler.NewTaskHandler(useCase), middleware.NewAuth(verifierMock{}))
	// HTTP unit tests isolate Task transport with a fake authenticated identity.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer unit-test")
		router.ServeHTTP(w, r)
	})
}
