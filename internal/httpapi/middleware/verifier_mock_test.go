package middleware

var _ TokenVerifier = verifierMock{}

type verifierMock struct {
	userID int64
	err    error
}

func (v verifierMock) Verify(string) (int64, error) { return v.userID, v.err }
