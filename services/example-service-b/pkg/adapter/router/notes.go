package router

import (
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/iamtoken"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/module/note"
	"github.com/gofiber/fiber/v3"
)

func RegisterNotes(router fiber.Router, service note.Service) {
	group := router.Group("/notes")
	group.Post("", iamtoken.RequirePermission("note:create"), note.CreateHandler(service))
}
