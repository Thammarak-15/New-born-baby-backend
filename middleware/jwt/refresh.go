package auth

import (
	"fmt"

	configCache "new-born-baby-backend/config/cache"
	mssResponse "new-born-baby-backend/helpers/models/response_api"

	"github.com/gofiber/fiber/v2"
)

func AuthRefreshToken() fiber.Handler {
	return CheckRefreshToken
}

func CheckRefreshToken(c *fiber.Ctx) error {
	result := mssResponse.Result{}
	refreshToken := string(c.Request().Header.Cookie("refresh_token"))
	if refreshToken == "" {
		fmt.Println("err auth refreshToken")
		result.SetUnAuth()
		return c.Status(fiber.StatusUnauthorized).JSON(result)
	}

	refreshTokenString := ""
	configCache.CachingCtx().Get(refreshToken, &refreshTokenString)
	if refreshToken == "" {
		result.SetUnAuth()
		return c.Status(fiber.StatusUnauthorized).JSON(result)
	}

	// c.Locals("refresh_token", refreshToken)
	// c.Locals("uid", uid)
	return c.Next()
}
