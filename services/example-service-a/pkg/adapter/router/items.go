package router

import (
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/iamtoken"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/module/item"
	"github.com/gofiber/fiber/v3"
)

func RegisterItems(router fiber.Router, service item.Service) {
	group := router.Group("/items")
	group.Get("", iamtoken.RequirePermission("item:read"), item.GetAllHandler(service))
	group.Post("", iamtoken.RequirePermission("item:create"), item.CreateHandler(service))
}
