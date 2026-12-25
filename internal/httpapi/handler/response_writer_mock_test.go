package handler

import (
	"errors"
	"net/http"
)

var _ http.ResponseWriter = (*responseWriterMock)(nil)

type responseWriterMock struct {
	header http.Header
	status int
}

func (w *responseWriterMock) Header() http.Header    { return w.header }
func (w *responseWriterMock) WriteHeader(status int) { w.status = status }
func (w *responseWriterMock) Write([]byte) (int, error) {
	return 0, errors.New("private-token-in-writer-error")
}
