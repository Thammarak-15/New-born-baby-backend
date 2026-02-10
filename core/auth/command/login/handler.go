package login

import (
	"fmt"
	oneIdProfile "new-born-baby-backend/application/one_id/get_account"
	loginOneIdSv "new-born-baby-backend/application/one_id/login"
	configCache "new-born-baby-backend/config/cache"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPassword "new-born-baby-backend/helpers/password"
	helperToken "new-born-baby-backend/helpers/token"
	models "new-born-baby-backend/integration/entities_model"
	jwtAuth "new-born-baby-backend/middleware/jwt"
	"time"
)

func (service *LoginService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	getDetail, _ := service.MemberRepository.GetByLogin(request.Username)
	if getDetail == nil {

		loginModel := loginOneIdSv.RequestModel{}
		loginModel.Username = request.Username
		loginModel.Password = request.Password
		loginModel.ClientId = configEnv.GetCfg().OneId.ClientId
		loginModel.ClientSecret = configEnv.GetCfg().OneId.ClientSecret
		loginModel.GrantType = "password"

		loginOneId, err := loginOneIdSv.Request(loginModel)
		if err != nil {
			result.SetUnauthorizedResponse() // not found "Not Found OneId"
			return result, err
		}
		if loginOneId == nil {
			result.SetUnauthorizedResponse() // not found "Member"
			return result, fmt.Errorf("Unauthorized")
		}
		oneIdProfileModel := oneIdProfile.RequestModel{}
		oneIdProfileModel.AccessToken = loginOneId.AccessToken
		getProfile, err := oneIdProfile.Request(oneIdProfileModel)
		if err != nil {
			result.SetExternalServiceError(err.Error())
			return result, err
		}

		memberModel := models.Member{}
		memberModel.IsActive = true
		memberModel.IsOneId = true
		memberModel.Firstname = getProfile.FirstNameTh
		memberModel.Lastname = getProfile.LastNameTh
		memberModel.Username = loginOneId.Username

		createMember, err := service.MemberRepository.FirstOrCreate(&memberModel)
		if err != nil {
			result.SetInternalServerError()
			return result, err
		}

		getDetail = createMember
	} else {
		if getDetail.IsOneId == false {
			if !helperPassword.CheckPasswordHash(request.Password, getDetail.Password) {
				result.SetIsWrongResponse()
				return result, fmt.Errorf("Password is wrong")
			}
		}
	}

	if getDetail.IsActive == false {
		result.SetUnauthorizedResponse()
		return result, fmt.Errorf("Unauthorized")
	}

	requestJwt := jwtAuth.JwtRequestModel{
		Uid:       getDetail.Uid.String(),
		FirstName: getDetail.Firstname,
		LastName:  getDetail.Lastname,
		RoleId:    getDetail.RoleId,
	}
	accessToken, err := jwtAuth.CreateMemberToken(requestJwt)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	session, err := helperToken.GenToken(64)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	refreshToken, err := helperToken.GenToken(64)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	sessionKey := "session-ups-aed::" + session
	if err := configCache.CachingCtx().Set(sessionKey, accessToken, 5*time.Minute); err != nil {
		result.SetInternalServerError()
		return result, err
	}
	c.SetCookiesLogin("session", sessionKey)

	durationRefresh := 24 * time.Hour
	if request.IsRememberMe {
		durationRefresh = 7 * 24 * time.Hour
	}

	refreshKey := "refresh-token-ups-aed::" + refreshToken
	if err := configCache.CachingCtx().Set(refreshKey, getDetail.Uid.String(), durationRefresh); err != nil {
		result.SetInternalServerError()
		return result, err
	}
	c.SetCookiesLogin("refresh_token", refreshKey)

	resultData := ResultModel{
		AccessToken: accessToken,
	}

	result.SetOK(resultData)
	return result, nil
}
