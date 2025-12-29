package models

import "time"

type Task struct {
	ID          int       `json:"id" db:"id" example:"1"`
	Title       string    `json:"title" db:"title" example:"Изучить GO"`
	Description string    `json:"description" db:"description" example:"Пройти базовый курс по GO"`
	Completed   bool      `json:"completed" db:"completed" example:"false"`
	CreatedAt   time.Time `json:"created_at" db:"created_at" example:"2025-12-29T15:40:23Z"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at" example:"2025-12-29T15:40:23Z"`
}

type CreateTaskInput struct {
	Title       string `json:"title" validate:"required,min=1,max=255" example:"Изучить GO"`
	Description string `json:"description" validate:"max=1000" example:"Пройти базовый курс по GO"`
	Completed   bool   `json:"completed" example:"false"`
}

type UpdateTaskInput struct {
	Title       *string `json:"title,omitempty" validate:"omitempty,min=1,max=255" example:"Изучить GO"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=1000" example:"Пройти базовый курс по GO"`
	Completed   *bool   `json:"completed,omitempty" example:"true"`
}