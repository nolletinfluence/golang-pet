package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"restapi-tasks/internal/models"

	"github.com/jmoiron/sqlx"
)

type TaskStore struct {
	db *sqlx.DB
}

func NewTaskStore(db *sqlx.DB) *TaskStore {
	return &TaskStore{db: db}
}

func (s *TaskStore) GetAll(ctx context.Context) ([]models.Task, error) {
	var tasks []models.Task

	query := "SELECT id, title, description, completed, created_at, updated_at FROM tasks order by created_at desc"
	err := s.db.SelectContext(ctx, &tasks, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}
	return tasks, nil
}

func (s *TaskStore) GetById(ctx context.Context, id int) (*models.Task, error) {
	var task models.Task

	query := "SELECT id, title, description, completed, created_at, updated_at FROM tasks WHERE id = $1"
	err := s.db.GetContext(ctx, &task, query, id)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task with id %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	return &task, nil
}

func (s *TaskStore) Create(ctx context.Context, input models.CreateTaskInput) (*models.Task, error) {
	var task models.Task

	query := `INSERT INTO tasks (title, description, completed, created_at, updated_at) VALUES ($1, $2, $3, $4, $5) RETURNING id, title, description, completed, created_at, updated_at`

	now := time.Now()

	err := s.db.QueryRowxContext(ctx, query, input.Title, input.Description, input.Completed, now, now).StructScan(&task)

	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	return &task, nil
}

func (s *TaskStore) Update(ctx context.Context, id int, input models.UpdateTaskInput) (*models.Task, error) {
	var setParts []string
	var args []interface{}
	argPos := 1

	if input.Title != nil {
		setParts = append(setParts, fmt.Sprintf("title = $%d", argPos))
		args = append(args, *input.Title)
		argPos++
	}
	if input.Description != nil {
		setParts = append(setParts, fmt.Sprintf("description = $%d", argPos))
		args = append(args, *input.Description)
		argPos++
	}
	if input.Completed != nil {
		setParts = append(setParts, fmt.Sprintf("completed = $%d", argPos))
		args = append(args, *input.Completed)
		argPos++
	}

	if len(setParts) == 0 {
		return s.GetById(ctx, id)
	}

	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argPos))
	args = append(args, time.Now())
	argPos++

	args = append(args, id)
	whereClause := fmt.Sprintf("WHERE id = $%d", argPos)

	query := fmt.Sprintf(`UPDATE tasks SET %s %s RETURNING id, title, description, completed, created_at, updated_at`,
		strings.Join(setParts, ", "), whereClause)

	var updatedTask models.Task
	err := s.db.QueryRowxContext(ctx, query, args...).StructScan(&updatedTask)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task with id %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	return &updatedTask, nil
}

func (s *TaskStore) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM tasks WHERE id = $1"

	result, err := s.db.ExecContext(ctx, query, id)

	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task with id %d not found", id)
	}

	return nil
}
