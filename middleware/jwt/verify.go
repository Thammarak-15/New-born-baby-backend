package auth

import (
	"fmt"
	"os"
	"strings"
	"time"

	configCache "new-born-baby-backend/config/cache"
	configEnv "new-born-baby-backend/config/env"
	mssResponse "new-born-baby-backend/helpers/models/response_api"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

type JwtRequestModel struct {
	Uid       string
	FirstName string
	LastName  string
	RoleId    string
}

func CreateMemberToken(request JwtRequestModel) (string, error) {
	// Create token
	token := jwt.New(jwt.SigningMethodHS256)
	// Set claims
	claims := token.Claims.(jwt.MapClaims)
	claims["uid"] = request.Uid
	claims["first_name"] = request.FirstName
	claims["last_name"] = request.LastName
	claims["role_id"] = request.RoleId
	claims["env"] = os.Getenv("ENV")
	claims["create_at"] = time.Now()
	claims["exp"] = time.Now().Add(5 * time.Minute).Unix()
	// Generate encoded token and send it as response.
	t, err := token.SignedString([]byte(configEnv.GetCfg().JwtKey))
	if err != nil {
		return "create_token_fail", err
	}
	// fmt.Println("token", t, email)
	return t, err
}

func AuthMember() fiber.Handler {
	return CheckToken
}

func jwtErrorMember(c *fiber.Ctx, err error) error {
	result := mssResponse.Result{}
	result.SetUnAuth()
	if err.Error() == "Missing or malformed JWT" {
		result := mssResponse.Result{}
		result.SetUnAuth()
		return c.Status(fiber.StatusUnauthorized).JSON(result)
	}

	return c.Status(fiber.StatusUnauthorized).JSON(result)
}

func SuccessHandler(c *fiber.Ctx) error {
	return c.Next()
}

// code ระดับยาน Enterprise
func CheckToken(c *fiber.Ctx) error {
	result := mssResponse.Result{}

	unauth := func() error {
		result.SetUnAuth()
		return c.Status(fiber.StatusUnauthorized).JSON(result)
	}

	auth := c.Get("Authorization")
	if auth == "" {
		return unauth()
	}

	tokenString := strings.SplitN(auth, " ", 2)
	if len(tokenString) != 2 || !strings.EqualFold(tokenString[0], "Bearer") {
		return unauth()
	}
	accessToken := tokenString[1]

	session := string(c.Request().Header.Cookie("session"))
	if session == "" {
		return unauth()
	}

	var cachedToken string
	if err := configCache.CachingCtx().Get(session, &cachedToken); err != nil || cachedToken == "" {
		return unauth()
	}

	if cachedToken != accessToken {
		return unauth()
	}

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(accessToken, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(configEnv.GetCfg().JwtKey), nil
	})

	if err != nil || !token.Valid {
		return unauth()
	}

	uid, ok := claims["uid"].(string)
	if !ok || uid == "" {
		return unauth()
	}

	c.Locals("uid", uid)

	return c.Next()
}

// func CheckToken(c *fiber.Ctx) error {
// 	result := mssResponse.Result{}
// 	session := string(c.Request().Header.Cookie("session"))
// 	if session == "" {
// 		fmt.Println("err auth session")
// 		result.SetUnAuth()
// 		return c.Status(fiber.StatusUnauthorized).JSON(result)
// 	}

// 	tokenString := ""
// 	configCache.CachingCtx().Get(session, &tokenString)
// 	if tokenString == "" {
// 		result.SetUnAuth()
// 		return c.Status(fiber.StatusUnauthorized).JSON(result)
// 	}

// 	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
// 		return []byte(configEnv.GetCfg().JwtKey), nil
// 	})

// 	if err != nil || !token.Valid {
// 		fmt.Println("err auth 1")
// 		result.SetUnAuth()
// 		return c.Status(fiber.StatusUnauthorized).JSON(result)
// 	}

// 	claims, ok := token.Claims.(jwt.MapClaims)
// 	if !ok {
// 		fmt.Println("err auth 2")
// 		result.SetUnAuth()
// 		return c.Status(fiber.StatusUnauthorized).JSON(result)
// 	}

// 	uid, ok := claims["uid"]
// 	if !ok || uid == nil || uid == "" {
// 		fmt.Println("err auth 3")
// 		result.SetUnAuth()
// 		return c.Status(fiber.StatusUnauthorized).JSON(result)
// 	}

// 	c.Locals("user", token)
// 	return c.Next()
// }
