package logout

import (
	"fmt"
	configCache "new-born-baby-backend/config/cache"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *LogoutService) Handler(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}

	session := c.GetCookie("session")
	if session != "" {
		if err := configCache.CachingCtx().Del(session); err != nil {
			fmt.Println("failed to delete session", err)
		}
		c.ClearCookiesLogin("session")
	}

	refreshToken := c.GetCookie("refresh_token")
	if refreshToken != "" {
		if err := configCache.CachingCtx().Del(refreshToken); err != nil {
			fmt.Println("failed to delete refresh token", err)
		}
		c.ClearCookiesLogin("refresh_token")
	}

	result.SetOK(nil)
	return result, nil
}
