package routes

import (
	"net/http"

	"todo-app/internal/handlers"
)

// SetupRoutes registers all Todo API routes.
func SetupRoutes(todoHandler *handlers.TodoHandler) *http.ServeMux {

	mux := http.NewServeMux()

	// Create a new Todo
	mux.HandleFunc("POST /todos", todoHandler.CreateTodo)

	// Get all Todos
	mux.HandleFunc("GET /todos", todoHandler.GetTodos)

	// Get a specific Todo by ID
	mux.HandleFunc("GET /todos/{id}", todoHandler.GetTodoByID)

	// Update an existing Todo
	mux.HandleFunc("PUT /todos/{id}", todoHandler.UpdateTodo)

	// Delete a Todo
	mux.HandleFunc("DELETE /todos/{id}", todoHandler.DeleteTodo)

	return mux
}