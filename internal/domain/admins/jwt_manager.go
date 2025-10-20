package admins

type JWTManager interface {
	GenerateToken(userID, email string) (string, error)
}
