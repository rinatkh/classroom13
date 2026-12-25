package authcase

import (
	"context"
	"errors"
	"strings"

	"github.com/rinatkh/classroom13/internal/user"
)

// PasswordHasher и TokenIssuer — небольшие интерфейсы потребителя. UseCase
// зависит от нужного поведения, а не от bcrypt и конкретной JWT-библиотеки.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenIssuer interface {
	Issue(userID int64) (string, error)
}

type UseCase struct {
	repository Repository
	hasher     PasswordHasher
	tokens     TokenIssuer
}

func New(repository Repository, hasher PasswordHasher, tokens TokenIssuer) *UseCase {
	return &UseCase{repository: repository, hasher: hasher, tokens: tokens}
}

func (uc *UseCase) Register(ctx context.Context, input user.RegisterInput) (user.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := input.Password
	if !strings.Contains(email, "@") || strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
		return user.User{}, user.ErrInvalidEmail
	}
	if len(password) < 8 || len(password) > 72 {
		return user.User{}, user.ErrWeakPassword
	}

	if _, err := uc.repository.GetByEmail(ctx, email); err == nil {
		return user.User{}, user.ErrAlreadyExists
	} else if !errors.Is(err, user.ErrNotFound) {
		return user.User{}, err
	}

	hash, err := uc.hasher.Hash(password)
	if err != nil {
		return user.User{}, err
	}

	return uc.repository.Create(ctx, user.User{Email: email, PasswordHash: hash})
}

func (uc *UseCase) Login(ctx context.Context, input user.LoginInput) (user.LoginResult, error) {
	if len(input.Password) < 8 || len(input.Password) > 72 {
		return user.LoginResult{}, user.ErrInvalidCredentials
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	value, err := uc.repository.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return user.LoginResult{}, user.ErrInvalidCredentials
		}
		return user.LoginResult{}, err
	}

	if err := uc.hasher.Compare(value.PasswordHash, input.Password); err != nil {
		return user.LoginResult{}, user.ErrInvalidCredentials
	}

	token, err := uc.tokens.Issue(value.ID)
	if err != nil {
		return user.LoginResult{}, err
	}
	return user.LoginResult{Token: token}, nil
}
