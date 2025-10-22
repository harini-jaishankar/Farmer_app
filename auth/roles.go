package auth

func IsRole(cRole, required string) bool {
	return cRole == required
}
