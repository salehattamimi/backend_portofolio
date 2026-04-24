package controller

import (
	helpers "backend/Helpers"
	"backend/service"

	"github.com/gofiber/fiber/v2"
)

func GetProjects(c *fiber.Ctx) error {
	projects, err := service.GetProjects()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    500,
			"status":  "error",
			"error":   "Failed to retrieve projects",
		})
	}
	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"code":    200,
		"status":  "success",
		"data":    projects,
	})
}

func CreateProject(c *fiber.Ctx) error {
	var req service.CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    400,
			"status":  "error",
			"error":   "Failed to parse request body",
		})
	}

	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    400,
			"status":  "error",
			"error":   helpers.FormatValidationError(err),
		})
	}

	project, err := service.CreateProject(req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    500,
			"status":  "error",
			"message": "Failed to create project",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"code":    201,
		"status":  "success",
		"message": "Project created successfully",
		"data":    project,
	})
}
