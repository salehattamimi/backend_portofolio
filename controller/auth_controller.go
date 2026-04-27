package controller

import (
	"backend/service"

	"github.com/gofiber/fiber/v2"
)

type authRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Register(c *fiber.Ctx) error {
	var req authRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    400,
			"status":  "error",
			"error":   "Failed to parse request body",
		})
	}

	if err := service.Register(req.Username, req.Password); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    500,
			"status":  "error",
			"error":   "Failed to register user",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"code":    201,
		"status":  "success",
		"message": "User registered succesfully",
	})
}

func Login(c *fiber.Ctx) error {
	var req authRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    400,
			"status":  "error",
			"error":   err.Error(),
		})
	}

	token, err := service.Login(req.Username, req.Password)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"code":    401,
			"status":  "error",
			"error":   err.Error(),
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"code":    200,
		"status":  "success",
		"token":   token,
	})
}
