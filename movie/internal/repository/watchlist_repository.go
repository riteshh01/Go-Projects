// CreateWatchlist()
// GetWatchlistById()
// GetAllWatchlists()
// UpdateWatchlist()
// DeleteWatchlist()

package repository

import (
    "context"
    "errors"
    "fmt"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "movie/internal/models"
)

type WatchlistRepository struct {
    DB *pgxpool.Pool
}




func (r *WatchlistRepository) CreateWatchlist(
    ctx context.Context,
    watchlist models.Watchlist,
) (models.Watchlist, error) {

    query := `
        INSERT INTO watchlists (
            name,
            description
        )
        VALUES ($1, $2)
        RETURNING
            id,
            name,
            description,
            created_at;
    `

    err := r.DB.QueryRow(
        ctx,
        query,
        watchlist.Name,
        watchlist.Description,
    ).Scan(
        &watchlist.ID,
        &watchlist.Name,
        &watchlist.Description,
        &watchlist.CreatedAt,
    )

    if err != nil {
        return models.Watchlist{}, fmt.Errorf(
            "failed to create watchlist: %w", err,
        )
    }

    return watchlist, nil
}




func (r *WatchlistRepository) GetWatchlistByID(
    ctx context.Context,
    id int64,
) (models.Watchlist, error) {

    var watchlist models.Watchlist

    query := `
        SELECT
            id,
            name,
            description,
            created_at
        FROM watchlists
        WHERE id = $1;
    `

    err := r.DB.QueryRow(
        ctx,
        query,
        id,
    ).Scan(
        &watchlist.ID,
        &watchlist.Name,
        &watchlist.Description,
        &watchlist.CreatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return models.Watchlist{}, fmt.Errorf(
                "watchlist not found: %w", err,
            )
        }

        return models.Watchlist{}, fmt.Errorf(
            "failed to fetch watchlist: %w", err,
        )
    }

    return watchlist, nil
}




func (r *WatchlistRepository) GetAllWatchlists(
    ctx context.Context,
) ([]models.Watchlist, error) {

    query := `
        SELECT
            id,
            name,
            description,
            created_at
        FROM watchlists
        ORDER BY created_at DESC;
    `

    rows, err := r.DB.Query(ctx, query)

    if err != nil {
        return nil, fmt.Errorf(
            "failed to fetch watchlists: %w", err,
        )
    }

    defer rows.Close()

    var watchlists []models.Watchlist

    for rows.Next() {
        var watchlist models.Watchlist

        err := rows.Scan(
            &watchlist.ID,
            &watchlist.Name,
            &watchlist.Description,
            &watchlist.CreatedAt,
        )

        if err != nil {
            return nil, fmt.Errorf(
                "failed to scan watchlist: %w", err,
            )
        }

        watchlists = append(watchlists, watchlist)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf(
            "error while iterating watchlists: %w", err,
        )
    }

    return watchlists, nil
}



func (r *WatchlistRepository) UpdateWatchlist(
    ctx context.Context,
    watchlist models.Watchlist,
) (models.Watchlist, error) {

    query := `
        UPDATE watchlists
        SET
            name = $1,
            description = $2
        WHERE id = $3
        RETURNING
            id,
            name,
            description,
            created_at;
    `

    err := r.DB.QueryRow(
        ctx,
        query,
        watchlist.Name,
        watchlist.Description,
        watchlist.ID,
    ).Scan(
        &watchlist.ID,
        &watchlist.Name,
        &watchlist.Description,
        &watchlist.CreatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return models.Watchlist{}, fmt.Errorf(
                "watchlist not found: %w", err,
            )
        }

        return models.Watchlist{}, fmt.Errorf(
            "failed to update watchlist: %w", err,
        )
    }

    return watchlist, nil
}



func (r *WatchlistRepository) DeleteWatchlist(
    ctx context.Context,
    id int64,
) error {

    query := `
        DELETE FROM watchlists
        WHERE id = $1
        RETURNING id;
    `

    var deletedID int64

    err := r.DB.QueryRow(
        ctx,
        query,
        id,
    ).Scan(&deletedID)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return fmt.Errorf(
                "watchlist not found: %w", err,
            )
        }

        return fmt.Errorf(
            "failed to delete watchlist: %w", err,
        )
    }

    return nil
}
