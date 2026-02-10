package fiber

import (
	"mime/multipart"
	"strings"
	"time"

	configCache "new-born-baby-backend/config/cache"
	configEnv "new-born-baby-backend/config/env"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

type FiberContext struct {
	*fiber.Ctx
}

func NewFiberContext(c *fiber.Ctx) *FiberContext {
	return &FiberContext{Ctx: c}
}

// composition over inheritance
type Context interface {
	BodyParser(interface{}) error
	SendResponse(int, interface{})
	Query(string) string
	Get(string) string
	SendString(string) error
	Params(key string) string
	FormFile(key string) (*multipart.FileHeader, error)
	FormValue(key string) string
	MultipartForm() (*multipart.Form, error)
	Send(body []byte) error
	Set(key, val string)
	GetUrl() string
	IP() string
	GetReq() string
	SetCookiesLogin(name, val string)
	ClearCookiesLogin(name string)
	GetJWT() *jwt.Token
	GetCookie(name string) string
	Redirect(location string, status ...int) error
	SetStatus(status int)
}

func (c *FiberContext) Set(key, val string) {
	c.Ctx.Set(key, val)
}

func (c *FiberContext) Send(body []byte) error {
	return c.Ctx.Send(body)
}

func (c *FiberContext) SendString(body string) error {
	return c.Ctx.SendString(body)
}

func (c *FiberContext) BodyParser(body interface{}) error {
	return c.Ctx.BodyParser(body)
}

func (c *FiberContext) SendResponse(code int, res interface{}) {
	c.Status(code).JSON(res)
}

// func (c *FiberContext) GetJWT() *jwt.Token {
// 	user := c.Ctx.Locals("user")
// 	if user == nil {
// 		return nil
// 	}
// 	return user.(*jwt.Token)
// }

func (c *FiberContext) GetJWT() *jwt.Token {
	if user := c.Ctx.Locals("user"); user != nil {
		if token, ok := user.(*jwt.Token); ok {
			return token
		}
	}

	session := string(c.Ctx.Request().Header.Cookie("session"))
	if session == "" {
		return nil
	}

	token := ""
	configCache.CachingCtx().Get(session, &token)
	if token == "" {
		return nil
	}

	tokens, _ := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(configEnv.GetCfg().JwtKey), nil
	})

	return tokens
}

func (c *FiberContext) Query(key string) string {
	return strings.TrimSpace(c.Ctx.Query(key))
}

func (c *FiberContext) Get(key string) string {
	return c.Ctx.Get(key)
}

func (c *FiberContext) Params(key string) string {
	return strings.TrimSpace(c.Ctx.Params(key))
}

func (c *FiberContext) FormFile(key string) (*multipart.FileHeader, error) {
	return c.Ctx.FormFile(key)
}

func (c *FiberContext) FormValue(key string) string {
	return c.Ctx.FormValue(key)
}

func (c *FiberContext) MultipartForm() (*multipart.Form, error) {
	return c.Ctx.MultipartForm()
}

func (c *FiberContext) GetUrl() string {
	return c.Ctx.OriginalURL()
}

func (c *FiberContext) IP() string {
	return c.Ctx.IP()
}

func (c *FiberContext) GetReq() string {
	if strings.HasPrefix(c.Get("Content-Type"), "application/json") {
		return "json"
	}
	if strings.HasPrefix(c.Get("Content-Type"), "multipart/form-data") {
		return "form-data"
	}

	return ""
}

func (c *FiberContext) SetCookiesLogin(name, val string) {

	c.Ctx.Cookie(&fiber.Cookie{
		Name:     name,
		Value:    val,
		HTTPOnly: true,
		Secure:   true,
		SameSite: fiber.CookieSameSiteNoneMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})
}

func (c *FiberContext) ClearCookiesLogin(name string) {
	c.Ctx.Cookie(&fiber.Cookie{
		Name:     name,
		HTTPOnly: true,
		Secure:   true,
		SameSite: fiber.CookieSameSiteNoneMode,
	})
}

func (c *FiberContext) GetCookie(name string) string {
	return c.Ctx.Cookies(name)
}

func (c *FiberContext) Redirect(location string, status ...int) error {
	return c.Ctx.Redirect(location, status...)
}

func (c *FiberContext) SetStatus(status int) {
	c.Ctx.Status(status)
}
