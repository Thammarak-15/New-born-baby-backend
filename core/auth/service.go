package auth

import (
	loginService "new-born-baby-backend/core/auth/command/login"
	logoutService "new-born-baby-backend/core/auth/command/logout"
	refreshTokenService "new-born-baby-backend/core/auth/command/refresh_token"
	SendOTPService "new-born-baby-backend/core/auth/command/send_otp"
	verifyOTPService "new-born-baby-backend/core/auth/command/verify_otp"
	getCurrentUserService "new-born-baby-backend/core/auth/query/get_current_user"
)

type AuthService struct {
	LoginService          *loginService.LoginService
	LogoutService         *logoutService.LogoutService
	VerifyOTPService      *verifyOTPService.VerifyOTPService
	SendOTPService        *SendOTPService.SendOTPService
	GetCurrentUserService *getCurrentUserService.GetCurrentUserService
	RefreshTokenService   *refreshTokenService.RefreshTokenService
}

func NewAuthService(
	loginService *loginService.LoginService,
	logoutService *logoutService.LogoutService,
	verifyOTPService *verifyOTPService.VerifyOTPService,
	SendOTPService *SendOTPService.SendOTPService,
	getCurrentUserService *getCurrentUserService.GetCurrentUserService,
	refreshTokenService *refreshTokenService.RefreshTokenService,
) *AuthService {
	return &AuthService{
		LoginService:          loginService,
		LogoutService:         logoutService,
		VerifyOTPService:      verifyOTPService,
		SendOTPService:        SendOTPService,
		GetCurrentUserService: getCurrentUserService,
		RefreshTokenService:   refreshTokenService,
	}
}
