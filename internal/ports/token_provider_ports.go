package ports

type TokenProvider interface {
	GenerateAccessToken(userID uint64, role string) (string, error)
}
