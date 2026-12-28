+--------------------------------------+----------------------------------+
| COMMAND                              | DESCRIPTION                      |
+--------------------------------------+----------------------------------+
| psql                                 | Connect to PostgreSQL            |
| psql -d postgres                     | Connect to postgres database     |
| psql -U riteshpatel -d postgres      | Connect with username            |
| \l                                   | List all databases                |
| \du                                  | List all users/roles              |
| \c movie_db                          | Connect to movie_db               |
| \conninfo                            | Show current connection          |
| \dt                                  | List all tables                   |
| \d movies                            | Show movies table structure      |
| \dn                                  | List all schemas                  |
| \q                                   | Exit PostgreSQL                   |
| \?                                   | Show psql commands                |
+--------------------------------------+----------------------------------+

+----------------------------------------------------------+--------------------------+
| COMMAND                                                  | DESCRIPTION              |
+----------------------------------------------------------+--------------------------+
| CREATE DATABASE movie_db;                                | Create database          |
| DROP DATABASE movie_db;                                  | Delete database          |
| ALTER DATABASE movie_db RENAME TO films_db;              | Rename database          |
| CREATE USER ritesh WITH PASSWORD 'password';             | Create user               |
| DROP USER ritesh;                                        | Delete user               |
| GRANT ALL PRIVILEGES ON DATABASE movie_db TO ritesh;     | Grant privileges          |
| REVOKE ALL PRIVILEGES ON DATABASE movie_db FROM ritesh;  | Revoke privileges         |
+----------------------------------------------------------+--------------------------+

+----------------------------------------------------------+--------------------------+
| COMMAND                                                  | DESCRIPTION              |
+----------------------------------------------------------+--------------------------+
| CREATE TABLE movies (...);                               | Create table             |
| DROP TABLE movies;                                       | Delete table             |
| DROP TABLE IF EXISTS movies;                             | Delete if exists         |
| ALTER TABLE movies ADD COLUMN rating FLOAT;              | Add column               |
| ALTER TABLE movies DROP COLUMN rating;                   | Delete column            |
| ALTER TABLE movies RENAME TO films;                      | Rename table             |
| TRUNCATE TABLE movies;                                   | Delete all rows          |
| TRUNCATE TABLE movies RESTART IDENTITY;                  | Delete rows and reset ID |
| \dt                                                      | List tables              |
| \d movies                                                | Describe table           |
+----------------------------------------------------------+--------------------------+


+--------------------------------------+----------------------------------+
| COMMAND                              | DESCRIPTION                      |
+--------------------------------------+----------------------------------+
| pwd                                  | Show current directory           |
| ls                                   | List files and folders           |
| ls -la                               | List all including hidden files  |
| cd movie-api                         | Enter folder                     |
| cd ..                                | Go one directory back            |
| cd ~                                 | Go to home directory             |
| cd /path/to/folder                   | Go to specific directory         |
| mkdir movie-api                      | Create folder                    |
| mkdir -p a/b/c                       | Create nested folders            |
| find . -type d                       | Find all directories             |
| find . -print                        | Show complete folder structure   |
+--------------------------------------+----------------------------------+


+--------------------------------------+----------------------------------+
| COMMAND                              | DESCRIPTION                      |
+--------------------------------------+----------------------------------+
| touch main.go                        | Create empty file                |
| cat main.go                          | Read file contents               |
| cat > main.go                        | Write content into file          |
| cat >> main.go                       | Append content to file           |
| nano main.go                         | Edit file using Nano             |
| vim main.go                          | Edit file using Vim              |
| open main.go                         | Open with default Mac app        |
| head -n 10 main.go                   | Show first 10 lines              |
| tail -n 10 main.go                   | Show last 10 lines               |
| wc -l main.go                        | Count lines                      |
+--------------------------------------+----------------------------------+

+--------------------------------------+----------------------------------+
| COMMAND                              | DESCRIPTION                      |
+--------------------------------------+----------------------------------+
| rm main.go                           | Delete file                      |
| rm -i main.go                        | Delete with confirmation        |
| rm *.go                              | Delete all Go files              |
| rmdir folder                         | Delete empty folder              |
| rm -r folder                         | Delete folder and contents       |
| rm -ri folder                        | Interactive folder deletion      |
| rm -rf folder                        | Force delete folder and contents |
+--------------------------------------+----------------------------------+


+--------------------------------------+----------------------------------+
| COMMAND                              | DESCRIPTION                      |
+--------------------------------------+----------------------------------+
| mv old.go new.go                     | Rename file                      |
| mv main.go internal/                | Move file                        |
| mv old_folder new_folder            | Rename folder                    |
| cp main.go backup.go                | Copy file                        |
| cp -R internal backup               | Copy folder recursively          |
| mv file.go ../                       | Move file one level up           |
+--------------------------------------+----------------------------------+


+--------------------------------------+----------------------------------+
| COMMAND                              | DESCRIPTION                      |
+--------------------------------------+----------------------------------+
| find . -name "*.go"                  | Find all Go files                |
| find . -name "*.sql"                 | Find all SQL files               |
| find . -name "main.go"               | Find specific file               |
| find . -type f                       | Find all files                   |
| grep -r "CreateMovie" .              | Search text in project           |
| grep -rn "TODO" internal/            | Search text with line numbers    |
| history                             | Show command history             |
| which go                            | Locate Go executable             |
| which psql                          | Locate PostgreSQL executable     |
+--------------------------------------+----------------------------------+


+--------------------------------------+----------------------------------+
| COMMAND                              | DESCRIPTION                      |
+--------------------------------------+----------------------------------+
| go version                           | Check Go version                 |
| go mod init movie-api                | Initialize Go module             |
| go get github.com/jackc/pgx/v5       | Install pgx dependency           |
| go mod tidy                          | Clean dependencies               |
| go run ./cmd/api                     | Run application                  |
| go build ./...                       | Build all packages               |
| go test ./...                        | Run all tests                    |
| go test -v ./...                     | Run tests with details           |
| go fmt ./...                         | Format Go code                   |
| go vet ./...                         | Check suspicious code            |
| go list ./...                        | List project packages            |
+--------------------------------------+----------------------------------+


+--------------------------------------+----------------------------------+
| SHORTCUT                             | DESCRIPTION                      |
+--------------------------------------+----------------------------------+
| CTRL + C                             | Stop running process             |
| CTRL + L                             | Clear terminal                   |
| CTRL + R                             | Search command history           |
| CTRL + A                             | Move cursor to beginning         |
| CTRL + E                             | Move cursor to end               |
| TAB                                  | Autocomplete                     |
| UP ARROW                             | Previous command                 |
| DOWN ARROW                           | Next command                     |
| CMD + K                              | Clear terminal screen            |
+--------------------------------------+----------------------------------+


Your development roadmap
1. Completed
    Database and migrations
   - Created movie_db.
   - Created movies, watchlist, reviews.
   - Successfully executed migration using golang-migrate.
2. Next step
    Configuration and database connection
   - Create .env configuration.
   - Load environment variables using godotenv.
   - Connect PostgreSQL using pgxpool.
   - Verify connection using Ping().
3. Models and DTOs
   - Movie, Watchlist, Review models.
   - Separate request and response DTOs.
4. Repository layer
   - Write PostgreSQL queries.
   - Implement Create, Get, Update and Delete operations.
5. Handlers and routes
   - Handle HTTP requests.
   - Decode JSON.
   - Validate inputs.
   - Return appropriate HTTP status codes.
6. Middleware and testing
   - Request logging.
   - Error handling.
   - Test APIs using Postman or curl.