package res_dto

import (
	"time"
)

type WatchListMovieResponse struct {
	ID int64 `json:"id"`
	WatchlistId int64 `json:"watchlist_id"`
	MovieId int64 `json:"movie_id"`
	Watched bool `json:"is_watched"`
	AddedAt time.Time `json:"added_at"`
}

type WatchListDetailsResponse struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	CreatedAt time.Time `json:"created_at"`
	Movies []WatchlistMovieDetail `json:"movies"`
}

type WatchlistMovieDetail struct {
    MovieID int64  `json:"movie_id"`
    Title   string `json:"title"`
    Genre   string `json:"genre"`
    Watched bool   `json:"watched"`
}