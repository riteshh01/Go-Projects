package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v4/pgxpool"
	"todo-app/internal/models"
)

// TodoRepository handles all database operations related to Todos.
type TodoRepository struct {
	DB *pgxpool.Pool
}

// CreateTodo inserts a new Todo into the database.
func (r *TodoRepository) CreateTodo(
	ctx context.Context,
	req models.CreateTodoRequest,
) (models.Todo, error) {
	query := `
		INSERT INTO todos (title, description, status)
		VALUES ($1, $2, $3)
		RETURNING id, title, COALESCE(description, ''), status, created_at, updated_at
	`

	var todo models.Todo

	err := r.DB.QueryRow(
		ctx, 
		query, 
		req.Title,
		req.Description,
		req.Status,
	).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Status,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		return models.Todo{}, fmt.Errorf("Failed to create todo: %w", err)
	}

	return todo, nil
}


// GetTodos fetches all Todos from the database.
func (r *TodoRepository) GetTodos(
	ctx context.Context,
) ([]models.Todo, error) {
// don't use coalesce function
	query := `
		SELECT id, title, COALESCE(description, ''), status, created_at, updated_at
		FROM todos
		ORDER BY id DESC
	`

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch todos: %w", err)
	}
	defer rows.Close()

	var todos []models.Todo

	for rows.Next() {
		var todo models.Todo

		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Status,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan todo: %w", err)
		}

		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error while iterating todos: %w", err)
	}

	return todos, nil
}


// GetTodoByID fetches a single Todo using its ID.
func (r *TodoRepository) GetTodoByID(
	ctx context.Context,
	id int64,
) (models.Todo, error) {

	query := `
		SELECT id, title, COALESCE(description, ''), status, created_at, updated_at
		FROM todos
		WHERE id = $1
	`

	var todo models.Todo

	err := r.DB.QueryRow(ctx, query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Status,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		return models.Todo{}, fmt.Errorf("failed to fetch todo: %w", err)
	}

	return todo, nil
}

// UpdateTodo updates an existing Todo.
func (r *TodoRepository) UpdateTodo(
	ctx context.Context,
	id int64,
	req models.CreateTodoRequest,
) (models.Todo, error) {

	query := `
		UPDATE todos
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING id, title, COALESCE(description, ''), status, created_at, updated_at
	`

	var todo models.Todo

	err := r.DB.QueryRow(
		ctx,
		query,
		req.Title,
		req.Description,
		req.Status,
		id,
	).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Status,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		return models.Todo{}, fmt.Errorf("failed to update todo: %w", err)
	}

	return todo, nil
}

// DeleteTodo deletes a Todo using its ID.
func (r *TodoRepository) DeleteTodo(
	ctx context.Context,
	id int64,
) error {

	query := `DELETE FROM todos WHERE id = $1`
// here we have to make sure that the id is not null
	result, err := r.DB.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("todo not found")
	}

	return nil
}