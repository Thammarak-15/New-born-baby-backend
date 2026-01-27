package auth

import (
	loginService "new-born-baby-backend/core/auth/command/login"
	logoutService "new-born-baby-backend/core/auth/command/logout"
)

type AuthService struct {
	LoginService  *loginService.LoginService
	LogoutService *logoutService.LogoutService
}

func NewAuthService(
	loginService *loginService.LoginService,
	logoutService *logoutService.LogoutService,
) *AuthService {
	return &AuthService{
		LoginService:  loginService,
		LogoutService: logoutService,
	}
}
