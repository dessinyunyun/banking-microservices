package note

import (
	"net/http"

	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/adapter/presenter"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/entity"
	request "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/gofiber/fiber/v3"
)

func CreateHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		input := new(entity.CreateNoteInput)
		if err := request.Body(c, input); err != nil {
			return err
		}
		result, err := service.Create(c.Context(), input)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusCreated, presenter.NewNoteResponse(result))
	}
}
