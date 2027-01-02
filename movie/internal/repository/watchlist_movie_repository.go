package repository

import (
    "context"
    "errors"
    "fmt"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "movie/internal/models"
)

type WatchlistMovieRepository struct {
    DB *pgxpool.Pool
}



func (r *WatchlistMovieRepository) AddMovieToWatchlist(
    ctx context.Context,
    watchlistID int64,
    movieID int64,
) (models.WatchlistMovie, error) {

    var watchlistMovie models.WatchlistMovie

    query := `
        INSERT INTO watchlist_movies (
            watchlist_id,
            movie_id
        )
        VALUES ($1, $2)
        RETURNING
            id,
            watchlist_id,
            movie_id,
            watched,
            added_at;
    `

    err := r.DB.QueryRow(
        ctx,
        query,
        watchlistID,
        movieID,
    ).Scan(
        &watchlistMovie.ID,
        &watchlistMovie.WatchlistID,
        &watchlistMovie.MovieID,
        &watchlistMovie.Watched,
        &watchlistMovie.AddedAt,
    )

    if err != nil {
        return models.WatchlistMovie{}, fmt.Errorf(
            "failed to add movie to watchlist: %w", err,
        )
    }

    return watchlistMovie, nil
}



func (r *WatchlistMovieRepository) RemoveMovieFromWatchlist(
    ctx context.Context,
    watchlistID int64,
    movieID int64,
) error {

    query := `
        DELETE FROM watchlist_movies
        WHERE watchlist_id = $1
        AND movie_id = $2
        RETURNING id;
    `

    var deletedID int64

    err := r.DB.QueryRow(
        ctx,
        query,
        watchlistID,
        movieID,
    ).Scan(&deletedID)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return fmt.Errorf(
                "movie not found in watchlist: %w", err,
            )
        }

        return fmt.Errorf(
            "failed to remove movie from watchlist: %w", err,
        )
    }

    return nil
}




func (r *WatchlistMovieRepository) GetMoviesInWatchlist(
    ctx context.Context,
    watchlistID int64,
) ([]models.WatchlistMovie, error) {

    query := `
        SELECT
            id,
            watchlist_id,
            movie_id,
            watched,
            added_at
        FROM watchlist_movies
        WHERE watchlist_id = $1
        ORDER BY added_at DESC;
    `

    rows, err := r.DB.Query(
        ctx,
        query,
        watchlistID,
    )

    if err != nil {
        return nil, fmt.Errorf(
            "failed to fetch watchlist movies: %w", err,
        )
    }

    defer rows.Close()

    var watchlistMovies []models.WatchlistMovie

    for rows.Next() {
        var item models.WatchlistMovie

        err := rows.Scan(
            &item.ID,
            &item.WatchlistID,
            &item.MovieID,
            &item.Watched,
            &item.AddedAt,
        )

        if err != nil {
            return nil, fmt.Errorf(
                "failed to scan watchlist movie: %w", err,
            )
        }

        watchlistMovies = append(watchlistMovies, item)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf(
            "error while iterating watchlist movies: %w", err,
        )
    }

    return watchlistMovies, nil
}




func (r *WatchlistMovieRepository) UpdateWatchedStatus(
    ctx context.Context,
    watchlistID int64,
    movieID int64,
    watched bool,
) (models.WatchlistMovie, error) {

    var item models.WatchlistMovie

    query := `
        UPDATE watchlist_movies
        SET watched = $1
        WHERE watchlist_id = $2
        AND movie_id = $3
        RETURNING
            id,
            watchlist_id,
            movie_id,
            watched,
            added_at;
    `

    err := r.DB.QueryRow(
        ctx,
        query,
        watched,
        watchlistID,
        movieID,
    ).Scan(
        &item.ID,
        &item.WatchlistID,
        &item.MovieID,
        &item.Watched,
        &item.AddedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return models.WatchlistMovie{}, fmt.Errorf(
                "movie not found in watchlist: %w", err,
            )
        }

        return models.WatchlistMovie{}, fmt.Errorf(
            "failed to update watched status: %w", err,
        )
    }

    return item, nil
}
