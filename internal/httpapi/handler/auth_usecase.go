package handler

import (
	"context"

	"github.com/rinatkh/classroom13/internal/user"
)

// Обработчик описывает только те действия, которые вызывает сам.
type AuthUseCase interface {
	Register(ctx context.Context, input user.RegisterInput) (user.User, error)
	Login(ctx context.Context, input user.LoginInput) (user.LoginResult, error)
}
