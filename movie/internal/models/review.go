package models

import (
    "time"
    "github.com/shopspring/decimal"
)

type Review struct {
    ID        int64
    MovieID   int64
    Rating    decimal.Decimal
    Review    *string
    CreatedAt time.Time
    UpdatedAt time.Time
}