package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
	"todo-app/internal/config"
	"todo-app/internal/database"
	"todo-app/internal/handlers"
	"todo-app/internal/repository"
	"todo-app/internal/routes"
)

func main() {

	// 1. Load application configuration
	cfg := config.LoadConfig()
	println("server port is ", cfg.ServerPort)

	// berfore check the database is connect or not

	// 2. Connect to PostgreSQL
	db, err := database.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	defer db.Close()

	fmt.Println("Database connected successfully! 🟢")

	// 3. Initialize Todo Repository
	todoRepo := &repository.TodoRepository{
		DB: db,
	}

	// 4. Initialize Todo Handler
	todoHandler := &handlers.TodoHandler{
		Repo: todoRepo,
	}

	// 5. Setup HTTP Routes
	mux := routes.SetupRoutes(todoHandler)

	// 6. Configure HTTP Server
	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 7. Start HTTP Server
	fmt.Println("🚀 Todo API server running on " + cfg.ServerPort)

	err = server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		log.Fatal("HTTP server failed: ", err)
	// here only we have to kill our server
	}

}