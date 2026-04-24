package main

import (
	"backend/config"
	"backend/models"
	"backend/routes"
)

func main() {

	app := config.NewApp()
	config.ConnectDatabase()
	config.DB.AutoMigrate(
		&models.Stack{},
		&models.Project{},
	)
	routes.SetupRoutes(app)

	app.Listen(":8080")
}
