package service

import (
	"backend/models"
	"backend/repository"
)

type CreateProjectRequest struct {
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description"`
	Link        string `json:"link" validate:"omitempty,url"`
	StackIDs    []uint `json:"stack_ids"`
}

func GetProjects() ([]models.Project, error) {
	return repository.GetAllProjects()
}

func CreateProject(req CreateProjectRequest) (models.Project, error) {

	var stacks []models.Stack

	if err := repository.GetStacksByIDs(req.StackIDs, &stacks); err != nil {
		return models.Project{}, err
	}

	project := models.Project{
		Name:        req.Name,
		Description: req.Description,
		Link:        req.Link,
		Stacks:      stacks,
	}

	return repository.CreateProject(project)

}
