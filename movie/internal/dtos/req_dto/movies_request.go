// movie add krna
// movie delete krna
// movie edit krna

package req_dto

type CreateMovieRequest struct {
	Title string `json:"title"`
	Genre string `json:"genre"`
	Description string `json:"description"`
	ReleaseYear int `json:"release_year"`
	Director string `json:"director"`
	Duration int `json:"duration"`
}

type UpdateMovieRequest struct {
	Title string `json:"title"`
	Genre string `json:"genre"`
	Description string `json:"description"`
	ReleaseYear int `json:"release_year"`
	Director string `json:"director"`
	Duration int `json:"duration"`
}

type PatchMovieRequest struct {
	Title string *`json:"title"`
	Genre string *`json:"genre"`
	Description string *`json:"description"`
	ReleaseYear int *`json:"release_year"`
	Director string *`json:"director"`
	Duration int *`json:"duration"`
}

// Lekin future mein agar tum PATCH implement karoge, toh partial update ke liye pointer fields (*string, *int) ya custom optional-field handling ki zarurat pad sakti hai, isko mai future me dekhunga