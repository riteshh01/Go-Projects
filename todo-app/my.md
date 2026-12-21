in this file I'm writing that what I'm doing while making this project 

mkdir todo-app
cd todo-app
go mod init todo-app

mkdir -p cmd/api
mkdir -p internal/config
mkdir -p internal/databse
mkdir -p internal/models
mkdir -p internal/handlers
mkdir -p internal/repository
mkdir -p migrations

find . -type d --> using this we can see directories in the current project in short d = directory 


// now we move to the database

psql --version
pg_isready

psql postgres;
--> it open psql shell for the postgres

\q --> it exit the psql shell 

list all the databases = \l

connect to specific database = \c databasename

list all tables in the current database = \dt

exit the psql shell = \q


// now I have to move to the project directory

go get github.com/jackc/pgx/v5 --> this is going to communicate with postgres
go get github.com/joho/godotenv --> it loads environment variables from .env

go get github.com/jackc/pgx/v5/stdlib
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file


now I have made touch .env file
and then touch .env.example file

cat file_name --> it is going to print the file name
ls --> it is going to list all the files in the current directory



now we are going to focus on the main.go file and then after that we will focues on database.go file 

now we are going to install database migration file which is golang-migrate

go get -u github.com/golang-migrate/migrate/v4
go get -u github.com/golang-migrate/migrate/v4/database/postgres
go get -u github.com/golang-migrate/migrate/v4/source/file

go get github.com/jackc/pgx/v4
go mod tidy


gofmt -w internal/database/database.go --> we can format the code using this