# Project: BookShelf API — Personal Book Tracker

## 1. Project Overview

BookShelf is a simple backend REST API built entirely using Go. It allows users to manage a personal collection of books.

Users can:
- Add new books.
- View all saved books.
- View a particular book by its ID.
- Update book information.
- Delete books.

The main objective is to learn Go syntax, understand how backend APIs work, and practice connecting Go with PostgreSQL without using any web framework.

## 2. Database Requirements

Create one PostgreSQL table named `books`.

| Column | Data Type | Description |
|---|---|---|
| id | BIGSERIAL | Unique book ID |
| title | VARCHAR(150) | Book title |
| author | VARCHAR(100) | Book author |
| status | VARCHAR(20) | Reading status |
| created_at | TIMESTAMP | Book creation date |

Possible book statuses:
- `want_to_read`
- `reading`
- `completed`

Example book:

```json
{
  "title": "The Go Programming Language",
  "author": "Alan A. A. Donovan",
  "status": "reading"
}
```

## 3. API Endpoints

Implement the following five CRUD endpoints:

| HTTP Method | Endpoint | Description |
|---|---|---|
| POST | /books | Add a new book |
| GET | /books | Retrieve all books |
| GET | /books/{id} | Retrieve a book by ID |
| PUT | /books/{id} | Update an existing book |
| DELETE | /books/{id} | Delete a book by ID |

Use appropriate HTTP status codes:
- 200 OK — Successful retrieval or update.
- 201 Created — Book successfully created.
- 204 No Content — Book successfully deleted.
- 400 Bad Request — Invalid request data.
- 404 Not Found — Book does not exist.
- 500 Internal Server Error — Unexpected server or database error.

## 4. Project Structure

Keep the project structure simple:

```text
bookshelf/
│
├── main.go
│
├── config/
│   └── config.go
│
├── database/
│   └── database.go
│
├── models/
│   └── book.go
│
├── handlers/
│   └── book_handler.go
│
├── repository/
│   └── book_repository.go
│
├── migrations/
│   └── 001_create_books.sql
│
├── .env
├── .env.example
└── go.mod
```

### Responsibilities

- `main.go`: Initializes the application and starts the HTTP server.
- `config.go`: Loads environment variables.
- `database.go`: Establishes the PostgreSQL connection.
- `book.go`: Defines the Book struct and related data structures.
- `book_repository.go`: Contains SQL queries and database CRUD operations.
- `book_handler.go`: Handles HTTP requests and sends JSON responses.
- `001_create_books.sql`: Creates the books table.

## 5. Technologies

Use:
- Go standard library.
- PostgreSQL.
- pgx for PostgreSQL connectivity.
- godotenv for environment variable management.
- golang-migrate for database migrations.
- Postman for API testing.

### Restrictions

Do not use:
- Gin
- Fiber
- Echo
- Gorilla Mux
- GORM
- Any other web framework or ORM.

Use Go's built-in `net/http` package and `http.NewServeMux()` for routing.

## 6. Go Concepts to Learn

| Go Concept | Where It Will Be Used |
|---|---|
| Structs | Defining the Book model |
| Functions | Implementing CRUD operations |
| Pointers | Passing and modifying data |
| Slices | Working with multiple books |
| Maps | Working with JSON and dynamic data where appropriate |
| Error handling | Handling database and HTTP errors |
| encoding/json | Encoding and decoding JSON |
| net/http | Creating HTTP handlers and routes |
| defer | Closing resources |
| context | Managing database query cancellation and timeouts |
| Interfaces | Optional future improvement |

## 7. Development Roadmap

Build the project step by step.

### Phase 1: Project Setup
- Initialize the Go module.
- Create the project folders.
- Install required dependencies.
- Configure environment variables.

### Phase 2: Database Connection
- Create a PostgreSQL database.
- Write the database migration.
- Connect Go with PostgreSQL using pgx.
- Understand database connection pooling.

### Phase 3: Book Model
- Create the Book struct.
- Understand Go struct tags.
- Understand JSON encoding and decoding.

### Phase 4: Repository Layer
Implement the following functions:
- CreateBook()
- GetAllBooks()
- GetBookByID()
- UpdateBook()
- DeleteBook()

Learn how Go executes SQL queries and handles database errors.

### Phase 5: HTTP Handlers
- Create handlers for all five endpoints.
- Read incoming JSON requests.
- Validate request data.
- Send appropriate JSON responses.
- Handle errors and HTTP status codes.

### Phase 6: Routing
- Use `http.NewServeMux()`.
- Register all API routes.
- Connect routes with their respective handlers.

### Phase 7: Testing
Use Postman to test:
- Creating a book.
- Retrieving all books.
- Retrieving a book by ID.
- Updating a book.
- Deleting a book.
- Handling invalid IDs and malformed JSON.

## 8. Future Improvements (Not Required Initially)

After completing the basic CRUD API, optionally add:
- Search books by title or author.
- Filter books by reading status.
- Add pagination.
- Add input validation.
- Add logging middleware.
- Write unit tests.
- Implement graceful server shutdown.

## 9. Final Learning Objective

The primary objective is to build a complete backend CRUD API using Go without relying on a web framework.

Focus on:
1. Understanding Go syntax.
2. Writing functions and structs independently.
3. Understanding pointers, slices, and error handling.
4. Learning how HTTP requests and responses work.
5. Connecting Go applications with PostgreSQL.
6. Understanding how different backend components communicate.

**Important:** Keep the first version simple. Do not introduce authentication, complex middleware, advanced architecture, or unnecessary abstractions. Focus on understanding every line of code while building the project.