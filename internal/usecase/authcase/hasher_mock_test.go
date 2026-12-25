package authcase

import (
	"errors"
)

var _ PasswordHasher = hasherMock{}

type hasherMock struct{}

func (hasherMock) Hash(password string) (string, error) { return "hash:" + password, nil }
func (hasherMock) Compare(hash, password string) error {
	if hash != "hash:"+password {
		return errors.New("mismatch")
	}
	return nil
}
