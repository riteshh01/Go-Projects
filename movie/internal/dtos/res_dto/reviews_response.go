package res_dto

type Movie struct {
    ID    int64
    Title string
}

type Review struct {
    ID      int64
    MovieID int64
    Rating  float64
}

type MovieWithReviews struct {
    Movie   Movie
    Reviews []Review
}