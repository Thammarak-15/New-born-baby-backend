package auth

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *AuthController) GetCurrentUser(c ctx.Context) (responseApi.Result, error) {
	return sv.AuthService.GetCurrentUserService.Handler(c)
}
