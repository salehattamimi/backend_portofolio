package service

import (
	"backend/models"
	"backend/repository"
)

func GetStacks() ([]models.Stack, error) {
	return repository.GetAllStacks()
}

func CreateStack(stack *models.Stack) error {
	return repository.CreateStack(stack)
}
