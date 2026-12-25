package authcase

var _ TokenIssuer = issuerMock{}

type issuerMock struct{}

func (issuerMock) Issue(userID int64) (string, error) { return "token-for-1", nil }
