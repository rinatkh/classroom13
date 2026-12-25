package authcase

import (
	"context"

	"github.com/rinatkh/classroom13/internal/user"
)

// Repository описан рядом с UseCase, который потребляет это поведение.
// Memory implementation находится во внешнем пакете repository/memory.
type Repository interface {
	Create(ctx context.Context, value user.User) (user.User, error)
	GetByEmail(ctx context.Context, email string) (user.User, error)
}
