package authcase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rinatkh/classroom13/internal/user"
)

func TestRegisterHashesPassword(t *testing.T) {
	repository := &repositoryMock{}
	uc := New(repository, hasherMock{}, issuerMock{})

	created, err := uc.Register(context.Background(), user.RegisterInput{
		Email: "  ALICE@example.com ", Password: "secret123",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if created.Email != "alice@example.com" {
		t.Fatalf("Email = %q", created.Email)
	}
	if repository.created.PasswordHash != "hash:secret123" {
		t.Fatalf("PasswordHash = %q", repository.created.PasswordHash)
	}
	if repository.created.PasswordHash == "secret123" {
		t.Fatal("plaintext password was stored")
	}
}

func TestRegisterDuplicate(t *testing.T) {
	repository := &repositoryMock{byEmail: map[string]user.User{
		"alice@example.com": {ID: 1, Email: "alice@example.com"},
	}}
	uc := New(repository, hasherMock{}, issuerMock{})

	_, err := uc.Register(context.Background(), user.RegisterInput{
		Email: "alice@example.com", Password: "secret123",
	})
	if !errors.Is(err, user.ErrAlreadyExists) {
		t.Fatalf("error = %v, want user.ErrAlreadyExists", err)
	}
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{name: "correct password", password: "secret123"},
		{name: "wrong password", password: "wrong-pass", wantErr: user.ErrInvalidCredentials},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &repositoryMock{byEmail: map[string]user.User{
				"alice@example.com": {ID: 1, Email: "alice@example.com", PasswordHash: "hash:secret123"},
			}}
			uc := New(repository, hasherMock{}, issuerMock{})
			result, err := uc.Login(context.Background(), user.LoginInput{
				Email: "alice@example.com", Password: tt.password,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && result.Token == "" {
				t.Fatal("empty token")
			}
		})
	}
}

func TestLoginHidesMissingUser(t *testing.T) {
	uc := New(&repositoryMock{}, hasherMock{}, issuerMock{})
	_, err := uc.Login(context.Background(), user.LoginInput{
		Email: "missing@example.com", Password: "secret123",
	})
	if !errors.Is(err, user.ErrInvalidCredentials) {
		t.Fatalf("error = %v, want user.ErrInvalidCredentials", err)
	}
}

func TestPasswordIsNotTrimmed(t *testing.T) {
	repo := &repositoryMock{}
	uc := New(repo, hasherMock{}, issuerMock{})
	_, err := uc.Register(context.Background(), user.RegisterInput{Email: "alice@example.com", Password: "  secret123  "})
	if err != nil {
		t.Fatal(err)
	}
	if repo.created.PasswordHash != "hash:  secret123  " {
		t.Fatalf("hash=%q", repo.created.PasswordHash)
	}
	if _, err := uc.Login(context.Background(), user.LoginInput{Email: "ALICE@example.com", Password: "  secret123  "}); err != nil {
		t.Fatalf("login=%v", err)
	}
	if _, err := uc.Login(context.Background(), user.LoginInput{Email: "alice@example.com", Password: "secret123"}); !errors.Is(err, user.ErrInvalidCredentials) {
		t.Fatalf("trimmed login=%v", err)
	}
}

func TestRegisterRejectsInvalidInput(t *testing.T) {
	for _, tt := range []struct {
		email, password string
		want            error
	}{
		{"missing-at", "secret123", user.ErrInvalidEmail},
		{"alice@example.com", "short", user.ErrWeakPassword},
		{"alice@example.com", strings.Repeat("x", 73), user.ErrWeakPassword},
	} {
		_, err := New(&repositoryMock{}, hasherMock{}, issuerMock{}).Register(context.Background(), user.RegisterInput{Email: tt.email, Password: tt.password})
		if !errors.Is(err, tt.want) {
			t.Fatalf("register=%v want=%v", err, tt.want)
		}
	}
}
