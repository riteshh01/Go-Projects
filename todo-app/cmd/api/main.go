
package main

import (
	"fmt"
	"log"

	"todo-app/internal/config"
	"todo-app/internal/database"
)

func main() {

	cfg := config.LoadConfig()

	db, err := database.ConnectDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Println("Database connected successfully! 🟢")

}
