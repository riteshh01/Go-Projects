package repository

import (
	"context"
	"errors"
	"fmt"
	"movie/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// this struct is going to handle all db operations related to movies
type MovieRepository struct {
	DB *pgxpool.Pool
}

// ab ham log query banayenge for create, update, patch, delete, list down of movies

// 1) Insert a movie inside the database
func (r *MovieRepository) CreateMovie(
	ctx context.Context,
	movie models.Movie,
) (models.Movie, error){
	query := `
		INSERT INTO movies (
		title,
		genre,
		description,
		release_year,
		director,
		duration
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING 
			id,
			title;
	`

	err := r.DB.QueryRow(
		ctx, 
		query, 
		movie.Title,
		movie.Genre,
		movie.Description,
		movie.ReleaseYear,
		movie.Director,
		movie.Duration,
	).Scan(
		&movie.ID,
		&movie.Title,
	)

	if err != nil {
		return models.Movie{}, fmt.Errorf("create movie: %w", err)
	}

	return movie, nil
}


// function to fetch a single movie details
func (r *MovieRepository) GetMovieByID(
	ctx context.Context,
	id int64,
) (models.Movie, error) {

	var movie models.Movie

	query := `
		SELECT
			id,
			title,
			genre,
			description,
			release_year,
			director,
			duration,
			created_at,
			updated_at
		FROM movies
		WHERE id = $1
	`
	err := r.DB.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&movie.ID,
		&movie.Title,
		&movie.Genre,
		&movie.Description,
		&movie.ReleaseYear,
		&movie.Director,
		&movie.Duration,
		&movie.CreatedAt,
		&movie.UpdatedAt,
	) 

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Movie{}, fmt.Errorf("movie not found: %w", err)
		}

		return models.Movie{}, fmt.Errorf(
			"failed to fetch movie details: %w",
			err,
		)
	}

	return movie, nil
}