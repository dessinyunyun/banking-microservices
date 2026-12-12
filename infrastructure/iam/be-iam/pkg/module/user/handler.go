package user

import (
	"net/http"

	requesttransport "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/adapter/presenter"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func GetAllHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.UserFilterDto)
		if err := requesttransport.Query(c, req); err != nil {
			return err
		}

		paginationInfo, err := svc.FindAll(c.Context(), req)
		if err != nil {
			return err
		}

		resp := pagination.Map(paginationInfo, func(user entity.UserDto) presenter.UserResp {
			return *new(presenter.UserResp).DtoToResp(&user)
		})

		return response.Send(c, http.StatusOK, resp)
	}
}

func CreateHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.UserInputDto)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		if _, err := svc.Create(c.Context(), req.InputToDto()); err != nil {
			return err
		}

		return response.Send(c, http.StatusCreated, nil)
	}
}

func GetUserByIDHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}

		foundUser, err := svc.FindByID(c.Context(), params.ID)
		if err != nil {
			return err
		}

		return response.Send(c, http.StatusOK, new(presenter.UserResp).DtoToResp(foundUser))
	}
}

func UpdateHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}

		req := new(entity.UserUpdateInputDto)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		updatedUser, err := svc.Update(c.Context(), req.InputToDto(params.ID))
		if err != nil {
			return err
		}

		return response.Send(c, http.StatusOK, new(presenter.UserResp).DtoToResp(updatedUser))
	}
}

func DeleteHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}

		if err := svc.Delete(c.Context(), params.ID); err != nil {
			return err
		}

		return response.Send(c, http.StatusNoContent, nil)
	}
}
