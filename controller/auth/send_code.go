package auth

import (
	"fmt"
	service "new-born-baby-backend/core/auth/command/send_otp"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *AuthController) SendOTP(c ctx.Context) (responseApi.Result, error) {
	request := new(service.RequestModel)
	if err := c.BodyParser(request); err != nil {
		fmt.Println(err)
	}

	return sv.AuthService.SendOTPService.Handler(c, *request)
}
