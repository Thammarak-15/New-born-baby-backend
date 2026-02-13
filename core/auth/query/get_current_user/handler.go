package me

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"

	"github.com/golang-jwt/jwt/v4"
)

func (service *GetCurrentUserService) Handler(c ctx.Context) (responseApi.Result, error) {
	claimJwt := c.GetJWT()
	claims := claimJwt.Claims.(jwt.MapClaims)
	uid := claims["uid"].(string)

	result := responseApi.Result{}

	if uid == "" {
		result.SetUnauthorizedResponse()
		return result, fmt.Errorf("Unauthorized")
	}

	getMember, err := service.MemberRepository.GetByUid(uid)
	if err != nil || getMember == nil || !getMember.IsActive {
		result.SetUnauthorizedResponse()
		return result, fmt.Errorf("Unauthorized")
	}

	resultData := ResultModel{
		Uid:       getMember.Uid.String(),
		Username:  getMember.Username,
		FirstName: getMember.FirstName,
		LastName:  getMember.LastName,
		Email:     getMember.Email,
		Phone:     getMember.Phone,
		RoleId:    getMember.RoleId,
	}

	result.SetOK(resultData)
	return result, nil
}
