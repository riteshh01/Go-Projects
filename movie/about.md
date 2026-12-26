# Project: CineTrack — Movie Collection Manager API

## 1. Project Overview

CineTrack is a backend-only Movie Collection Management System built using Go and PostgreSQL.

The main purpose of this project is to allow users to maintain their personal movie collection, manage their watchlist, track watched movies, add ratings and write reviews.

This project will expose RESTful APIs that can be tested using Postman.

**Important:** This is a learning project. Keep the architecture simple and beginner-friendly. Do not introduce unnecessary enterprise-level complexity.

## 2. Technology Stack

- **Programming Language:** Go (Golang)
- **HTTP Server:** Go standard library (`net/http`)
- **Database:** PostgreSQL
- **Database Driver:** pgx / pgxpool
- **Environment Variables:** godotenv
- **Database Migrations:** golang-migrate
- **API Testing:** Postman
- **Version Control:** Git and GitHub

Do not use Gin, Fiber, Echo, or other web frameworks. Use Go's standard `net/http` package.

## 3. Core Features and API Requirements

### Module 1: Movie Management

Users should be able to manage movie records.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/movies` | Add a new movie |
| GET | `/api/v1/movies` | Get all movies |
| GET | `/api/v1/movies/{id}` | Get a movie by ID |
| PUT | `/api/v1/movies/{id}` | Update movie details |
| DELETE | `/api/v1/movies/{id}` | Delete a movie |
| GET | `/api/v1/movies/search?q=` | Search movies by title |
| GET | `/api/v1/movies/genre/{genre}` | Filter movies by genre |
| GET | `/api/v1/movies/year/{year}` | Filter movies by release year |
| GET | `/api/v1/movies/top-rated` | Get highest-rated movies |
| GET | `/api/v1/movies/recent` | Get recently added movies |

### Module 2: Watchlist Management

Users should be able to maintain a list of movies they want to watch and track which movies they have already watched.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/watchlist/{movieId}` | Add movie to watchlist |
| GET | `/api/v1/watchlist` | Get all watchlist movies |
| DELETE | `/api/v1/watchlist/{movieId}` | Remove movie from watchlist |
| PATCH | `/api/v1/movies/{id}/watched` | Mark movie as watched or unwatched |

### Module 3: Movie Reviews and Ratings

Users should be able to rate movies and write reviews.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/movies/{id}/reviews` | Add a review and rating |
| GET | `/api/v1/movies/{id}/reviews` | Get all reviews for a movie |
| PUT | `/api/v1/reviews/{id}` | Update a review |
| DELETE | `/api/v1/reviews/{id}` | Delete a review |
| GET | `/api/v1/movies/{id}/rating` | Get average movie rating |

For this version, reviews do not need user accounts or individual user ownership.

### Module 4: Movie Statistics

Provide basic statistics using PostgreSQL aggregate queries.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/v1/stats/overview` | Get total movies, watched movies and watchlist count |
| GET | `/api/v1/stats/genres` | Get movie count by genre |
| GET | `/api/v1/stats/ratings` | Get rating distribution |

## 4. Database Design

Initially, create three tables.

### Table 1: movies

- id — BIGSERIAL PRIMARY KEY
- title — VARCHAR(255) NOT NULL
- description — TEXT
- genre — VARCHAR(100)
- release_year — INTEGER
- director — VARCHAR(255)
- duration — INTEGER (in minutes)
- created_at — TIMESTAMPTZ
- updated_at — TIMESTAMPTZ

### Table 2: watchlist

- id — BIGSERIAL PRIMARY KEY
- movie_id — BIGINT REFERENCES movies(id) ON DELETE CASCADE
- watched — BOOLEAN DEFAULT FALSE
- added_at — TIMESTAMPTZ

Add a unique constraint on movie_id so the same movie cannot be added to the watchlist multiple times.

### Table 3: reviews

- id — BIGSERIAL PRIMARY KEY
- movie_id — BIGINT REFERENCES movies(id) ON DELETE CASCADE
- rating — DECIMAL(2,1)
- review — TEXT
- created_at — TIMESTAMPTZ
- updated_at — TIMESTAMPTZ

Rating should be between 0 and 10.

## 5. Project Architecture

Use a simple layered architecture.

```text
Client (Postman)
      |
      v
Routes
      |
      v
Middleware
      |
      v
Handlers
      |
      v
Repository
      |
      v
PostgreSQL
```

### Responsibilities

**Routes**
- Register all API endpoints.
- Map HTTP methods and paths to their handlers.

**Middleware**
- Log incoming requests.
- Record HTTP method, URL, status code and response time.

**Handlers**
- Receive HTTP requests.
- Decode JSON request bodies.
- Validate incoming data.
- Call repository functions.
- Return appropriate HTTP responses.

**Repository**
- Contain database-related operations.
- Execute SQL queries.
- Handle database results and errors.

**Models**
- Define Go structs for movies, watchlist items and reviews.
- Define request structures where needed.

**Database**
- Manage PostgreSQL connection pooling.
- Provide database connection to repositories.

## 6. Suggested Folder Structure

```text
cinetrack/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── config/
│   │   └── config.go
│   │
│   ├── database/
│   │   └── postgres.go
│   │
│   ├── models/
│   │
│   ├── handlers/
│   │
│   ├── repository/
│   │
│   ├── routes/
│   │
│   └── middleware/
│
├── migrations/
│
├── .env
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

## 7. Development Rules

Follow these rules throughout development:

1. Build the project step by step, module by module.
2. Do not generate the entire project code at once.
3. Explain every important Go concept before using it.
4. Provide exact file names and file paths for every code change.
5. Keep code clean, readable and beginner-friendly.
6. Use meaningful variable and function names.
7. Use context.Context for database operations.
8. Use pgxpool for PostgreSQL connection management.
9. Use parameterized SQL queries to prevent SQL injection.
10. Handle errors properly and return appropriate HTTP status codes.
11. Keep database migrations separate from application code.
12. Add request logging middleware.
13. Do not expose internal database errors to API clients.
14. Test each API using Postman before moving to the next module.
15. Do not introduce unnecessary abstractions or interfaces without a clear reason.

## 8. Explicitly Out of Scope

Do not implement these features in the initial version:

- User registration or login.
- Authentication or JWT.
- Authorization or RBAC.
- Multiple users or user profiles.
- Frontend application.
- Redis.
- Microservices.
- Complex background jobs.
- External movie API integration.

The project should remain a straightforward backend REST API.

## 9. Development Phases

Follow this implementation order:

**Phase 1: Project Setup**
- Initialize Go module.
- Configure environment variables.
- Connect PostgreSQL using pgxpool.
- Configure database migrations.
- Create initial database tables.

**Phase 2: Movie CRUD**
- Create movie model and request structures.
- Implement movie repository functions.
- Implement movie handlers.
- Register movie routes.
- Test all CRUD APIs using Postman.

**Phase 3: Watchlist**
- Implement watchlist database operations.
- Add and remove movies.
- Fetch watchlist.
- Toggle watched status.

**Phase 4: Reviews and Ratings**
- Implement review CRUD.
- Calculate average movie ratings.
- Validate ratings and review data.

**Phase 5: Search and Filtering**
- Search movies by title.
- Filter by genre and release year.
- Implement pagination and sorting.
- Add top-rated and recently added endpoints.

**Phase 6: Statistics**
- Create overview API.
- Calculate genre-wise movie counts.
- Calculate rating distribution.

**Phase 7: Final Improvements**
- Add request logging middleware.
- Improve error handling.
- Test edge cases.
- Write API documentation.
- Prepare README with setup instructions and Postman examples.

## 10. Final Goal

The final result should be a working, backend-only Movie Collection Management API with approximately 23 endpoints.

The project should demonstrate practical understanding of:

- Go HTTP server development.
- REST API design.
- PostgreSQL and relational database design.
- SQL queries, joins and aggregations.
- CRUD operations.
- Request validation.
- Middleware and logging.
- Error handling.
- Database connection pooling.
- API testing.

**Start with Phase 1 only. Do not proceed to the next phase until the current phase is completed, tested and understood.**