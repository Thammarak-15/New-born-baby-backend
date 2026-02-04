package auth

import (
	loginService "new-born-baby-backend/core/auth/command/login"
	logoutService "new-born-baby-backend/core/auth/command/logout"
	SendOTPService "new-born-baby-backend/core/auth/command/send_otp"
	verifyOTPService "new-born-baby-backend/core/auth/command/verify_otp"
)

type AuthService struct {
	LoginService     *loginService.LoginService
	LogoutService    *logoutService.LogoutService
	VerifyOTPService *verifyOTPService.VerifyOTPService
	SendOTPService   *SendOTPService.SendOTPService
}

func NewAuthService(
	loginService *loginService.LoginService,
	logoutService *logoutService.LogoutService,
	verifyOTPService *verifyOTPService.VerifyOTPService,
	SendOTPService *SendOTPService.SendOTPService,
) *AuthService {
	return &AuthService{
		LoginService:     loginService,
		LogoutService:    logoutService,
		VerifyOTPService: verifyOTPService,
		SendOTPService:   SendOTPService,
	}
}
