package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/thekingofdata/internal/auth"
	"github.com/thekingofdata/internal/config"
	"github.com/thekingofdata/internal/handler"
	"github.com/thekingofdata/internal/repository"
	"github.com/thekingofdata/internal/router"
	"github.com/thekingofdata/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := pgx.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Cannot to connect to database: %v", err)
	}
	defer db.Close(context.Background())

	fmt.Println("Connection successfully!")

	tm := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	userRepo := repository.NewUserRepo(db)
	chairRepo := repository.NewChairRepo(db)
	userService := service.NewUserService(userRepo)
	chairService := service.NewChairService(chairRepo)

	userHandler := handler.NewUserHandler(*userService)
	chairHandler := handler.NewChairHandler(*chairService)
	authHandler := handler.NewAuthHandler(*userService, tm)

	r := router.New(userHandler, chairHandler, authHandler, tm)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}

}
