package controller

import (
	helpers "backend/Helpers"
	"backend/models"
	"backend/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New()

func GetStacks(c *fiber.Ctx) error {
	stacks, err := service.GetStacks()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    500,
			"status":  "error",
			"error":   "Failed to retrieve stacks",
		})
	}
	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"code":    200,
		"status":  "success",
		"data":    stacks,
	})
}

func CreateStacks(c *fiber.Ctx) error {
	stacks := new(models.Stack)
	if err := c.BodyParser(stacks); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    400,
			"status":  "error",
			"error":   "Failed to parse request body",
		})
	}

	if err := validate.Struct(stacks); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    400,
			"status":  "error",
			"error":   helpers.FormatValidationError(err),
		})
	}

	if err := service.CreateStack(stacks); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    500,
			"status":  "error",
			"error":   "Failed to create stack",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"code":    201,
		"status":  "success",
		"data":    stacks,
	})
}
