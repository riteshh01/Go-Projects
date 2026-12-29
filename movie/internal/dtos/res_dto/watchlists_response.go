package res_dto

import (
	"time"
)

// list down watchlist

type watchlistResponse struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	CreatedAt time.Time `json:"created_at"`
}