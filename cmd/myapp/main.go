package main

import (
	"log"
	"net/http"

	"abapi/internal/api"
	"abapi/internal/config"
	"abapi/internal/database"
	"abapi/internal/model"
	"abapi/internal/repository"
	"abapi/internal/service"
)

func main() {
	cfg := config.Load()

	// Initialize GORM
	db := database.New(cfg)
	database.Migrate(db, &model.User{}) // Auto-migrate schema

	userRepo := repository.NewUserRepo(db)
	userService := service.NewUserService(userRepo)
	router := api.NewRouter(cfg, userService)

	log.Printf("Listening on %s", cfg.ListenAddr)
	err := http.ListenAndServe(cfg.ListenAddr, router)
	if err != nil {
		log.Printf("Oops")
	}
}
