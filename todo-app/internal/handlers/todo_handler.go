package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"todo-app/internal/models"
	"todo-app/internal/repository"

	"github.com/jackc/pgx/v4"
)

// TodoHandler handles HTTP requests related to Todos.
type TodoHandler struct {
	Repo *repository.TodoRepository
}

// Helper function to send JSON responses.
func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(data)
}

// Helper function to send error responses.
func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{
		"error": message,
	})
}

// POST /todos
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTodoRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}
	defer r.Body.Close()

	if req.Title == "" {
		respondWithError(w, http.StatusBadRequest, "Title is required")
		return
	}

	if req.Status == "" {
		req.Status = "pending"
	}
	// for showing status we have to make enums of todo-status
	if req.Status != "pending" &&
		req.Status != "in_progress" &&
		req.Status != "completed" {
		respondWithError(w, http.StatusBadRequest, "Invalid todo status")
		return
	}

	todo, err := h.Repo.CreateTodo(r.Context(), req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create todo")
		return
	}

	respondWithJSON(w, http.StatusCreated, todo)
}

// GET /todos
func (h *TodoHandler) GetTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.Repo.GetTodos(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch todos")
		return
	}

	if todos == nil {
		todos = []models.Todo{}
	}

	respondWithJSON(w, http.StatusOK, todos)
}

// GET /todos/{id}
func (h *TodoHandler) GetTodoByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		respondWithError(w, http.StatusBadRequest, "Invalid todo ID")
		return
	}

	todo, err := h.Repo.GetTodoByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Todo not found")
			return
		}

		respondWithError(w, http.StatusInternalServerError, "Failed to fetch todo")
		return
	}

	respondWithJSON(w, http.StatusOK, todo)
}

// PUT /todos/{id}
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		respondWithError(w, http.StatusBadRequest, "Invalid todo ID")
		return
	}

	var req models.CreateTodoRequest

	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}
	defer r.Body.Close()

	if req.Title == "" {
		respondWithError(w, http.StatusBadRequest, "Title is required")
		return
	}

	if req.Status != "pending" &&
		req.Status != "in_progress" &&
		req.Status != "completed" {
		respondWithError(w, http.StatusBadRequest, "Invalid todo status")
		return
	}

	todo, err := h.Repo.UpdateTodo(r.Context(), id, req)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Todo not found")
			return
		}

		respondWithError(w, http.StatusInternalServerError, "Failed to update todo")
		return
	}

	respondWithJSON(w, http.StatusOK, todo)
}

// DELETE /todos/{id}
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		respondWithError(w, http.StatusBadRequest, "Invalid todo ID")
		return
	}

	err = h.Repo.DeleteTodo(r.Context(), id)
	if err != nil {
		if err.Error() == "todo not found" {
			respondWithError(w, http.StatusNotFound, "Todo not found")
			return
		}

		respondWithError(w, http.StatusInternalServerError, "Failed to delete todo")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{
		"message": "Todo deleted successfully",
	})
}