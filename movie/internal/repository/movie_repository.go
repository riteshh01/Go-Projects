package repository

import (
	"context"
	"errors"
	"fmt"
	"movie/internal/models"
	"github.com/jackc/pgx/v5"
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


// 2) function to fetch a single movie details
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
            return models.Movie{}, fmt.Errorf(
                "movie not found: %w",
                err,
            )
        }

        return models.Movie{}, fmt.Errorf(
            "failed to fetch movie details: %w",
            err,
        )
    }

    return movie, nil
}


// function to list down all the movies "offset = (page - 1)*limit"
func (r *MovieRepository) GetMovies(
	ctx context.Context,
	page int64, 
	limit int64,
	search string,
) ([]models.Movie, error){

	offset := (page - 1)*limit

	searchTerm := "%" + search + "%"

	query := `
		SELECT
			id, 
			title, 
			genre,
			release_year,
			director
		FROM movies
		WHERE
			title ILIKE $1
			OR director ILIKE $1
			OR genre ILIKE $1
		ORDER BY id ASC
		LIMIT $2
		OFFSET $3;
	`

	rows, err := r.DB.Query(
		ctx, 
		query,
		searchTerm,
		limit,
		offset,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch movies: %w", err)
	}
	defer rows.Close()

	var movies []models.Movie

	for rows.Next() {
		var movie models.Movie
		
		err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.Genre,
			&movie.ReleaseYear,
			&movie.Director,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan todo: %w", err)
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error while interating movies: %w", err)
	}

	return movies, nil
}


// function to update a movie
func (r *MovieRepository) UpdateMovie(
    ctx context.Context,
    id int64,
    movie models.Movie,
) (models.Movie, error) {

    query := `
        UPDATE movies
        SET
            title = $1,
            genre = $2,
            description = $3,
            release_year = $4,
            director = $5,
            duration = $6,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $7
        RETURNING
            id,
            title,
            genre,
            description,
            release_year,
            director,
            duration,
            created_at,
            updated_at;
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

        return models.Movie{}, fmt.Errorf("failed to update movie: %w", err)
    }

    return movie, nil
}


// function to delete a movie

func (r *MovieRepository) DeleteMovie(
	ctx context.Context,
	id int64,
) error {

	query := `DELETE FROM movies WHERE id = $1`

	result, err := r.DB.Exec(ctx, query, id)

	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	if result.RowsAffected() == 0{
		return errors.New("movie not found")
	}

	return nil
}