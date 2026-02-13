package refresh_token

import (
	"fmt"
	configCache "new-born-baby-backend/config/cache"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperToken "new-born-baby-backend/helpers/token"
	jwtAuth "new-born-baby-backend/middleware/jwt"
	"time"
)

func (service *RefreshTokenService) Handler(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}

	session := c.GetCookie("session")
	refreshToken := c.GetCookie("refresh_token")
	if session == "" || refreshToken == "" {
		result.SetUnauthorizedResponse()
		return result, fmt.Errorf("Unauthorized")
	}

	var uid string
	if err := configCache.CachingCtx().Get(refreshToken, &uid); err != nil || uid == "" {
		result.SetUnauthorizedResponse()
		return result, err
	}

	timeRemaining, err := configCache.TTLCache(refreshToken)
	if err != nil || timeRemaining <= 0 {
		result.SetUnauthorizedResponse()
		return result, err
	}

	// fmt.Println("timeRemaining :", timeRemaining)
	// fmt.Println("7*24*time.Hour :", 7*24*time.Hour)

	_ = configCache.CachingCtx().Del(session)
	_ = configCache.CachingCtx().Del(refreshToken)

	getMember, err := service.MemberRepository.GetByUid(uid)
	if err != nil || getMember == nil || !getMember.IsActive {
		result.SetUnauthorizedResponse()
		return result, err
	}

	requestJwt := jwtAuth.JwtRequestModel{
		Uid:       getMember.Uid.String(),
		FirstName: getMember.FirstName,
		LastName:  getMember.LastName,
		RoleId:    getMember.RoleId,
	}
	newAccessToken, err := jwtAuth.CreateMemberToken(requestJwt)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	// set ใหม่
	newSession, err := helperToken.GenToken(64)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	newRefresh, err := helperToken.GenToken(64)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	newSessionKey := "session-ups-aed::" + newSession
	if err := configCache.CachingCtx().Set(newSessionKey, newAccessToken, 5*time.Minute); err != nil {
		result.SetInternalServerError()
		return result, err
	}
	c.SetCookiesLogin("session", newSessionKey)

	newRefreshKey := "refresh-token-ups-aed::" + newRefresh
	if err := configCache.CachingCtx().Set(newRefreshKey, getMember.Uid.String(), timeRemaining); err != nil {
		result.SetInternalServerError()
		return result, err
	}
	c.SetCookiesLogin("refresh_token", newRefreshKey)

	resultData := ResultModel{
		AccessToken: newAccessToken,
	}

	result.SetOK(resultData)
	return result, nil
}
