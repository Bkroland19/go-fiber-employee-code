package routes

import(
	"github.com/Bkroland19/go-fiber-employee-api/controllers"
	"github.com/gofiber/fiber/v2"
) 

func SetupRoutes(app *fiber.App){
	api := app.Group("/api")

	auth := api.Group("/auth")
	auth.Post("/register", controllers.Register)
	auth.Post("/login", controllers.Login)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
		})
	})
}