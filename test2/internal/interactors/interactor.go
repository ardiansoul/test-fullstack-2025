package interactors

import "test2/internal/service/auth"

var AuthService *auth.AuthService

func Init() {
	AuthService = new(auth.AuthService)
}
