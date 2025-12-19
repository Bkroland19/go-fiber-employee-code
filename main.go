package main

import "log"
import "github.com/gofiber/fiber/v2"
import "github.com/Bkroland19/go-fiber-employee-api/config"
import "github.com/joho/godotenv"
// import "github.com/Bkroland19/go-fiber-employee-api/database"
// import "github.com/Bkroland19/go-fiber-employee-api/models"
import "github.com/Bkroland19/go-fiber-employee-api/routes"



func main(){

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	config.ConnectDB()
	app := fiber.New()

	routes.SetupRoutes(app)

	log.Fatal(app.Listen(":8080"))
}
