first I'm designing the database 

so there is 1 database and 3 tables that we are going to use 

1) movie table, 2) watchlist table, 3) reviews table

CREATE TABLE movies (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    genre VARCHAR(255) NOT NULL,
    description TEXT,
    release_year INTEGER NOT NULL,
    director VARCHAR(255) NOT NULL,
    duration INTEGER NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT check_release_year CHECK (release_year >= 1888),
    CONSTRAINT check_duration CHECK (duration > 0)
);

CREATE TABLE reviews (
    id BIGSERIAL PRIMARY KEY,
    movie_id BIGINT NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
    rating DECIMAL(2, 1) NOT NULL,
    review TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT check_rating CHECK (rating >= 0 AND rating <= 5)
);

CREATE TABLE watchlists (
    id BIGSERIAL PK,
    name VARCHAR(255),
    description TEXT, 
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
)


CREATE TABLE watchlist_movies (
    id BIGSERIAL PK,

    watchlist_id BIGINT NOT NULL REFERENCES watchlists(id) ON DELETE CASCADE,
    movie_id BIGINT NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
    
    watched BOOLEAN NOT NULL DEFAULT FALSE,
    added_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT unique_watchlist_movie UNIQUE (watchlist_id, movie_id)
)


Junction table relationship store karti hai, aur composite UNIQUE ensure karta hai ki same relationship duplicate na ho.


first routers => handlers => service layer(business logic) => respository layer => 