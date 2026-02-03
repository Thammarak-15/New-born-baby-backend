package auth

import (
	authService "new-born-baby-backend/core/auth"
)

type AuthController struct {
	AuthService *authService.AuthService
}

func NewAuthController(
	authService *authService.AuthService,
) *AuthController {
	return &AuthController{
		AuthService: authService,
	}
}
