package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"github.com/thekingofdata/internal/handler"
	"github.com/thekingofdata/internal/repository"
	"github.com/thekingofdata/internal/router"
	"github.com/thekingofdata/internal/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Unable to load .env file: %v", err)
	}

	db, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Cannot to connect to database: %v", err)
	}
	defer db.Close(context.Background())

	fmt.Println("Connection successfully!")

	userRepo := repository.NewUserRepo(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(*userService)

	r := router.New(userHandler)
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}

}
