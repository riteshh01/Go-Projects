package models

import "time"

type Watchlist struct {
    ID          int64
    Name        string
    Description *string
    CreatedAt   time.Time
}