package main

import (
	"movie/internal/config"
	"movie/internal/database"
	"fmt"
	"log"
)

func main(){

	cfg := config.LoadConfig()

	db, err := database.ConnectDB(cfg)

	if err != nil {
		log.Fatal("Database Connection Failed: ", err)
	}
	defer db.Close()

	fmt.Println("Database connected successfully! 🟢")
}