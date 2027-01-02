package models

import "time"

type WatchlistMovie struct {
    ID          int64
    WatchlistID int64
    MovieID     int64
    Watched     bool
    AddedAt     time.Time
}