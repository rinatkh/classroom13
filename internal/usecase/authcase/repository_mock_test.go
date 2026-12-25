package authcase

import (
	"context"

	"github.com/rinatkh/classroom13/internal/user"
)

var _ Repository = (*repositoryMock)(nil)

type repositoryMock struct {
	byEmail map[string]user.User
	created user.User
}

func (r *repositoryMock) Create(_ context.Context, value user.User) (user.User, error) {
	value.ID = 1
	r.created = value
	if r.byEmail == nil {
		r.byEmail = make(map[string]user.User)
	}
	r.byEmail[value.Email] = value
	return value, nil
}

func (r *repositoryMock) GetByEmail(_ context.Context, email string) (user.User, error) {
	value, ok := r.byEmail[email]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return value, nil
}
