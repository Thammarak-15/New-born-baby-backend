package me

import (
	"fmt"
	"new-born-baby-backend/config/cache"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	jwtAuth "new-born-baby-backend/middleware/jwt"
	"strings"
)

func (service *GetCurrentUserService) Handler(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}
	sessionID := c.GetCookie("session")

	if sessionID == "" {
		result.SetUnauthorizedResponse()
		return result, fmt.Errorf("Unauthorized")
	}

	var token string
	if err := cache.CachingCtx().Get(sessionID, &token); err != nil {
		result.SetUnauthorizedResponse()
		return result, fmt.Errorf("Unauthorized")
	}

	parts := strings.Split(sessionID, "::")
	if len(parts) != 2 {
		result.SetUnauthorizedResponse()
		return result, fmt.Errorf("Unauthorized")
	}
	uidNoHyphens := parts[1]

	if len(uidNoHyphens) == 32 {
		// format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
		//         0:8      8:12 12:16 16:20 20:32
		uid := uidNoHyphens[0:8] + "-" + uidNoHyphens[8:12] + "-" + uidNoHyphens[12:16] + "-" + uidNoHyphens[16:20] + "-" + uidNoHyphens[20:]

		member, err := service.MemberRepository.GetByUid(uid)
		if err != nil || member == nil {
			result.SetUnauthorizedResponse()
			return result, fmt.Errorf("Unauthorized")
		}

		requestJwt := jwtAuth.JwtRequestModel{
			Uid:       member.Uid.String(),
			FirstName: member.Firstname,
			LastName:  member.Lastname,
			RoleId:    member.RoleId,
		}
		createToken, err := jwtAuth.CreateMemberToken(requestJwt)
		if err != nil {
			result.SetInternalServerError()
			return result, err
		}

		resultData := ResultModel{
			Uid:         member.Uid.String(),
			Username:    member.Username,
			Firstname:   member.Firstname,
			Lastname:    member.Lastname,
			Email:       member.Email,
			Phone:       member.Phone,
			RoleId:      member.RoleId,
			AccessToken: createToken,
		}

		result.SetOK(resultData)
		return result, nil
	}

	result.SetUnauthorizedResponse()
	return result, fmt.Errorf("Unauthorized")
}
