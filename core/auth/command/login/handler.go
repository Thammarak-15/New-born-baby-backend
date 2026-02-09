package login

import (
	"fmt"
	oneIdProfile "new-born-baby-backend/application/one_id/get_account"
	loginOneIdSv "new-born-baby-backend/application/one_id/login"
	"new-born-baby-backend/config/cache"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPassword "new-born-baby-backend/helpers/password"
	models "new-born-baby-backend/integration/entities_model"
	jwtAuth "new-born-baby-backend/middleware/jwt"
	"strings"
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
			result.SetNotFound("Not Found OneId")
			return result, err
		}
		if loginOneId == nil {
			result.SetNotFound("Member")
			return result, fmt.Errorf("Not Found Member")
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
		memberModel.OneId = getProfile.ID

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
		} else {
			loginModel := loginOneIdSv.RequestModel{}
			loginModel.Username = request.Username
			loginModel.Password = request.Password
			loginModel.ClientId = configEnv.GetCfg().OneId.ClientId
			loginModel.ClientSecret = configEnv.GetCfg().OneId.ClientSecret
			loginModel.GrantType = "password"

			loginOneId, err := loginOneIdSv.Request(loginModel)
			if err != nil {
				result.SetNotFound("Not Found OneId")
				return result, err
			}
			oneIdProfileModel := oneIdProfile.RequestModel{}
			oneIdProfileModel.AccessToken = loginOneId.AccessToken
			getProfile, err := oneIdProfile.Request(oneIdProfileModel)
			if err != nil {
				result.SetExternalServiceError(err.Error())
				return result, err
			}
			updateValue := map[string]interface{}{}
			updateValue["firstname"] = getProfile.FirstNameTh
			updateValue["lastname"] = getProfile.LastNameTh
			updateValue["one_id"] = getProfile.ID
			service.MemberRepository.UpdateByUid(getDetail.Uid.String(), updateValue)
		}
	}
	requestJwt := jwtAuth.JwtRequestModel{
		Uid:       getDetail.Uid.String(),
		FirstName: getDetail.Firstname,
		LastName:  getDetail.Lastname,
		RoleId:    getDetail.RoleId,
	}
	createToken, err := jwtAuth.CreateMemberToken(requestJwt)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	// if configEnv.GetCfg().Env != "dev" {
	if c.GetCookie("session") == "" {
		sessionID := "session-new-born::" + strings.Replace(getDetail.Uid.String(), "-", "", -1)
		duration := time.Until(time.Now().Add(24 * time.Hour))
		cache.CachingCtx().Set(sessionID, createToken, duration)
		c.SetCookiesLogin("session", sessionID)
	}
	// }

	// resultData := ResultModel{
	// 	Uid:         getDetail.Uid.String(),
	// 	Username:    getDetail.Username,
	// 	Firstname:   getDetail.Firstname,
	// 	Lastname:    getDetail.Lastname,
	// 	Email:       getDetail.Email,
	// 	Phone:       getDetail.Phone,
	// 	RoleId:      getDetail.RoleId,
	// 	AccessToken: createToken,
	// }

	result.SetOK(nil)
	return result, nil
}
