package models

import "time"

type Project struct {
	ID          uint    `json:"id" gorm:"primaryKey"`
	Name        string  `json:"name" gorm:"type:varchar(150);not null"`
	Description string  `json:"description" gorm:"type:text;not null"`
	Link        string  `json:"link" gorm:"type:varchar(255);not null"`
	Stacks      []Stack `json:"stacks" gorm:"many2many:project_stacks;"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
