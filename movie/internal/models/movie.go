package models

import "time"

type Movie struct {
    ID          int64
    Title       string
    Genre       string
    Description string
    ReleaseYear int
    Director    string
    Duration    int
    CreatedAt   time.Time
    UpdatedAt   time.Time
}