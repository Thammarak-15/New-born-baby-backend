package fiber

import (
	"fmt"
	"net/http"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type FiberRouter struct {
	*fiber.App
}

func NewFiberRouter() *FiberRouter {

	app := fiber.New(fiber.Config{
		BodyLimit: 500 * 1024 * 1024,
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			// Status code defaults to 500
			code := ctx.Context().Response.StatusCode()

			// Retrieve the custom status code if it's an fiber.*Error
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			fmt.Println(err)
			// Send custom error page
			if err != nil {

				if code == 404 {
					return ctx.Status(code).JSON(fiber.Map{
						"status":     "404",
						"message_th": "ไม่พบข้อมูล",
						"message_en": "Not Found.",
					})
				}

				if code == 200 {
					// In case the SendFile fails
					return ctx.Status(500).JSON(fiber.Map{
						"status":     "500",
						"message_en": "Internal server error.",
						"message_th": "เกิดข้อผิดพลาดภายในเซิร์ฟเวอร์",
					})
				}

			}

			// Return from handler
			return nil

		},
	})
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH",
		AllowHeaders: "Origin, Content-Type, Authorization",
	}))
	app.Use(recover.New(recover.ConfigDefault))

	app.Use(logger.New(logger.Config{
		Format:     "${blue}${time} ${yellow}${status} - ${red}${latency} ${cyan}${method} ${path} ${green} ${ip} ${ua} ${reset}\n",
		TimeFormat: "02-Jan-2006 15:04:05",
		TimeZone:   "Asia/Bangkok",
		Output:     os.Stdout,
	}))

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(200).SendString("new-born-baby-backend")

	})

	return &FiberRouter{app}
}

func (f *FiberRouter) POST(path string, handler func(Context) (responseapi.Result, error)) {
	f.App.Post(path, NewFiberHandler(handler))
}

func (f *FiberRouter) GET(path string, handler func(Context) (responseapi.Result, error)) {
	f.App.Get(path, NewFiberHandler(handler))
}

func (f *FiberRouter) DELETE(path string, handler func(Context) (responseapi.Result, error)) {
	f.App.Delete(path, NewFiberHandler(handler))
}

func (f *FiberRouter) PUT(path string, handler func(Context) (responseapi.Result, error)) {
	f.App.Put(path, NewFiberHandler(handler))
}

func (f *FiberRouter) GET_RAW(path string, handler func(Context)) {
	f.App.Get(path, func(c *fiber.Ctx) error {
		handler(NewFiberContext(c))
		return nil
	})
}

func (f *FiberRouter) GROUP(path string, handler func(Context)) {
	f.App.Put(path, func(c *fiber.Ctx) error {
		handler(NewFiberContext(c))
		return nil
	})
}

func NewFiberHandler(handler func(Context) (responseapi.Result, error)) fiber.Handler {
	return func(c *fiber.Ctx) error {
		result, err := handler(NewFiberContext(c))
		if err != nil {
			if result.Status == "" {
				result.SetInternalServerError()
			}
		}

		status, _ := strconv.Atoi(result.Status)
		if status == 0 {
			status = http.StatusOK
		}

		return c.Status(status).JSON(result)
	}
}
func NewFiberHandlerRaw(handler func(Context)) fiber.Handler {
	return func(c *fiber.Ctx) error {
		handler(NewFiberContext(c))
		return nil
	}
}
