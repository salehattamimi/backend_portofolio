package repository

import (
	"backend/config"
	"backend/models"
)

func GetAllStacks() ([]models.Stack, error) {
	stacks := []models.Stack{}
	result := config.DB.Find(&stacks)
	return stacks, result.Error
}

func CreateStack(stack *models.Stack) error {
	result := config.DB.Create(stack)
	return result.Error
}
