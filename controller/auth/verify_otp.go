package auth

import (
	"fmt"
	service "new-born-baby-backend/core/auth/command/verify_otp"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *AuthController) VerifyOTP(c ctx.Context) (responseApi.Result, error) {
	request := new(service.RequestModel)
	if err := c.BodyParser(request); err != nil {
		fmt.Println(err)
	}

	return sv.AuthService.VerifyOTPService.Handler(c, *request)
}
