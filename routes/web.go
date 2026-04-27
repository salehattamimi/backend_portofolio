package routes

import (
	"backend/controller"
	"backend/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello toshiba")
	})

	api := app.Group("api")

	api.Post("/register", controller.Register)
	api.Post("/login", controller.Login)

	api.Use(middleware.JWTMiddleware())
	api.Get("/projects", controller.GetProjects)
	api.Post("/projects", controller.CreateProject)

	api.Get("/stacks", controller.GetStacks)
	api.Post("/stacks", controller.CreateStacks)

}
