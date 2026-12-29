package res_dto

import (
	"time"
)
// saare movies list krna

type MovieResponse struct {
	Id int64 `json:"id"`
    Title string `json:"title"`
    Genre string `json:"genre"`
    Description string `json:"description"`
    ReleaseYear int `json:"release_year"`
    Director string `json:"director"`
    Duration int64 `json:"duration"`
	CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

