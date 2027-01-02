// UpdateReview()	Existing review update karna	UPDATE
// DeleteReview()	Review delete karna	DELETE

package repository

import (
	"context"
	"fmt"
	"errors"
	"movie/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReviewRepository struct {
	DB *pgxpool.Pool
}


// CreateReview()
func(r *ReviewRepository) CreateReview(
		ctx context.Context,
		review models.Review,
)(models.Review, error){

	query := `
		INSERT INTO reviews (
			movie_id,
			rating,
			review
		)
		VALUES ($1, $2, $3, $4)
		RETURNING
			id, movie_id, rating, review;
		
	`

	err := r.DB.QueryRow(
		ctx,
		query,
		review.MovieID,
		review.Rating,
		review.Review,	
	).Scan(
		&review.ID,
		&review.MovieID,
		&review.Rating,
		&review.Review,
	)


	if err != nil {
		return models.Review{}, fmt.Errorf("failed to insert review: %w", err)
	}

	return review, nil
}


// GetReviewByID()
func(r *ReviewRepository) GetReviewByID(
		ctx context.Context,
		id int64,
)(models.Review, error){

	var review models.Review

	query := `
		SELECT 
			id,
			movie_id,
			rating,
			review,
			created_at,
			updated_at
		FROM reviews 
		WHERE id = $1
	`

	err := r.DB.QueryRow(
		ctx, 
		query,
		id,
	).Scan(
		&review.ID,
		&review.MovieID,
		&review.Rating,
		&review.Review,
		&review.CreatedAt,
		&review.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Review{}, fmt.Errorf("review not found: %w", err)
		}

		return models.Review{}, fmt.Errorf("failed to fetch review details: %w", err)
	}

	return review, nil
}

func(r *ReviewRepository) GetReviewsByMovieID(
	ctx context.Context,
	movie_id int64,
) ([]models.Review, error){

	query := `
		SELECT 
			id,
			movie_id,
			rating,
			review,
			created_at,
			updated_at
		FROM reviews
		WHERE movie_id = $1
	`

	rows, err := r.DB.Query(
		ctx,
		query,
		movie_id, 
	)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch reviews: %w", err)
	}
	defer rows.Close()

	var reviews []models.Review

	for rows.Next() {
		var review models.Review

		err := rows.Scan(
			&review.ID,
			&review.MovieID,
			&review.Rating,
			&review.Review,
			&review.CreatedAt,
			&review.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan todo: %w", err)
		}

		reviews = append(reviews, review)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error while iterating reviews: %w", err)
	}

	return reviews, nil
}



func (r *ReviewRepository) UpdateReview(
    ctx context.Context,
    review models.Review,
) (models.Review, error) {

    query := `
        UPDATE reviews
        SET
            rating = $1,
            review = $2,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $3
        RETURNING
            id,
            movie_id,
            rating,
            review,
            created_at,
            updated_at;
    `

    err := r.DB.QueryRow(
        ctx,
        query,
        review.Rating,
        review.Review,
        review.ID,
    ).Scan(
        &review.ID,
        &review.MovieID,
        &review.Rating,
        &review.Review,
        &review.CreatedAt,
        &review.UpdatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return models.Review{}, fmt.Errorf(
                "review not found: %w", err,
            )
        }

        return models.Review{}, fmt.Errorf(
            "failed to update review: %w", err,
        )
    }

    return review, nil
}



func (r *ReviewRepository) DeleteReview(
    ctx context.Context,
    id int64,
) error {

    query := `
        DELETE FROM reviews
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
                "review not found: %w", err,
            )
        }

        return fmt.Errorf(
            "failed to delete review: %w", err,
        )
    }

    return nil
}
