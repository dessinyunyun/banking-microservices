package oidcclient

import (
	"net/http"

	requesttransport "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/adapter/presenter"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func GetAllHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		filter := new(entity.OIDCClientFilter)
		if err := requesttransport.Query(c, filter); err != nil {
			return err
		}
		result, err := service.FindAll(c.Context(), filter)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, pagination.Map(result, func(value entity.OIDCClient) presenter.OIDCClientResp {
			return *presenter.OIDCClientToResp(&value)
		}))
	}
}

func GetByIDHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.ClientIDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		client, err := service.FindByID(c.Context(), params.ClientID)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, presenter.OIDCClientToResp(client))
	}
}
