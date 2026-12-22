package models
// we must differentiate data coming into your api and data going from your api
import (
	"time"
)

type Todo struct {
	ID int64 `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateTodoRequest struct {
	Title string `json:"title"`
	Description string `json:"description"`
	Status string `json:"status"`
}


