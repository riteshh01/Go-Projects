// watchlist create krna, watchlist edit krna, watchlist delete krna

package req_dto

type CreateWatchlistRequest struct {
	Name string `json:"name"`
	Description string `json:"description"`
}

type UpdateWatchlistRequest struct {
	Name string `json:"name"`
	Description string `json:"description"`
}

type PatchWatchlistRequest struct {
	Name string `json:"name"`,
	Description string `json:"description"`
}


