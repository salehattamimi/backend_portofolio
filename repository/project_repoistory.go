package repository

import (
	"backend/config"
	"backend/models"
)

func GetAllProjects() ([]models.Project, error) {
	var projects []models.Project
	result := config.DB.Preload("Stacks").Find(&projects)
	return projects, result.Error
}

func GetStacksByIDs(ids []uint, stacks *[]models.Stack) error {
	return config.DB.Where("id IN ?", ids).Find(stacks).Error
}

func CreateProject(project models.Project) (models.Project, error) {
	err := config.DB.Create(&project).Error
	return project, err
}
