package item

import (
	"net/http"

	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/adapter/presenter"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/entity"
	request "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/gofiber/fiber/v3"
)

func GetAllHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		filter := new(entity.ItemFilter)
		if err := request.Query(c, filter); err != nil {
			return err
		}
		result, err := service.FindAll(c.Context(), filter)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, pagination.Map(result, func(row entity.Item) presenter.ItemResponse { return *presenter.NewItemResponse(&row) }))
	}
}
func CreateHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		input := new(entity.CreateItemInput)
		if err := request.Body(c, input); err != nil {
			return err
		}
		result, err := service.Create(c.Context(), input)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusCreated, presenter.NewItemResponse(result))
	}
}
