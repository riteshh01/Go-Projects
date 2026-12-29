package req_dto 

type AddMovieToWatchlistRequest struct {
    MovieID int64 `json:"movie_id"`
}

type UpdateWatchlistMovieRequest struct {
    Watched bool `json:"watched"`
}

type PatchWatchlistMovieRequest struct {
	Watched bool `json:"watched"`
}