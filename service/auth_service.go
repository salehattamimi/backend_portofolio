package service

import (
	"backend/config"
	"backend/models"
	"backend/utils"

	"github.com/gofiber/fiber/v2"
)

func Register(username, password string) error {
	hashedPassword := utils.HashPassword(password)
	var existingUser models.User
	if err := config.DB.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return fiber.NewError(fiber.StatusBadRequest, "Username already exists")
	}
	user := models.User{
		Username: username,
		Password: hashedPassword,
	}
	result := config.DB.Create(&user)
	return result.Error
}

func Login(username, password string) (string, error) {
	var user models.User
	res := config.DB.Where("username = ?", username).First(&user)
	if res.Error != nil {
		return "", fiber.NewError(fiber.StatusUnauthorized, "Invalid username or password")
	}

	if !utils.ComparePassword(user.Password, password) {
		return "", fiber.NewError(fiber.StatusUnauthorized, "Invalid username or password")
	}

	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		return "", fiber.NewError(fiber.StatusInternalServerError, "Failed to generate token")
	}
	return token, nil
}
