package handler_test

import (
	"github.com/rinatkh/classroom13/internal/httpapi/middleware"
)

var _ middleware.TokenVerifier = verifierMock{}

type verifierMock struct{}

func (verifierMock) Verify(string) (int64, error) { return 1, nil }
