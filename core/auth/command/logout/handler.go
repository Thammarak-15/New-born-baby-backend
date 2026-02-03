package logout

import (
	"new-born-baby-backend/config/cache"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *LogoutService) Handler(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}

	sessionID := c.GetCookie("session")
	if sessionID != "" {
		cache.DelCache(sessionID)
		c.ClearCookiesLogin("session")
	}

	result.SetOK(nil)
	return result, nil
}
