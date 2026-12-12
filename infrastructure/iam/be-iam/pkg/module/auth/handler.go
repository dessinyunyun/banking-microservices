package auth

import (
	"net/http"

	requesttransport "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/iam/pkg/adapter/presenter"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func RegisterHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.RegisterInput)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		result, err := svc.Register(c.Context(), req)
		if err != nil {
			return err
		}

		return response.Send(c, http.StatusCreated, new(presenter.AuthResp).DtoToResp(result))
	}
}

func LoginHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.LoginInput)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		req.IPAddress = requesttransport.ClientIP(c, requesttransport.WithTrustedProxyHeaders())
		req.UserAgent = c.Get(fiber.HeaderUserAgent)

		result, err := svc.Login(c.Context(), req)
		if err != nil {
			return err
		}

		return response.Send(c, http.StatusOK, new(presenter.AuthResp).DtoToResp(result))
	}
}

func LogoutHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.LogoutInput)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		if err := svc.Logout(c.Context(), req); err != nil {
			return err
		}

		return response.Send(c, http.StatusOK, nil)
	}
}

func RefreshTokenHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.RefreshTokenInput)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		result, err := svc.RefreshToken(c.Context(), req.RefreshToken)
		if err != nil {
			return err
		}

		return response.Send(c, http.StatusOK, new(presenter.AuthResp).DtoToResp(result))
	}
}
