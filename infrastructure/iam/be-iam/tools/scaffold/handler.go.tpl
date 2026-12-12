package {{MODULE_NAME}}

import "github.com/gofiber/fiber/v3"

func GetAllHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		_ = svc
		return nil
	}
}
