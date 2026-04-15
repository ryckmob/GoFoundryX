package auth

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(r fiber.Router) {
	auth := r.Group("/auth")
	auth.Post("/users", CreateUserHandler)
	auth.Post("/users/login", LoginHandler)
	auth.Put("/users", UpdateUserHandler)
	auth.Delete("/users/:id", DeleteUserHandler)
	auth.Get("/users", ListUsersHandler)
}
