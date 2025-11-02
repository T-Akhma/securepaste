package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/just/securepaste/internal/config"
	"github.com/just/securepaste/internal/database"
	"github.com/just/securepaste/internal/handlers"
	"github.com/just/securepaste/internal/storage/postgres"
)

func main() {
	cfg := config.LoadConfig()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=/tmp port=5432 dbname=securepaste user=akhma sslmode=disable"
		fmt.Println("DATABASE_URL not found, using local fallback")
	} else {
		fmt.Println("DATABASE_URL loaded from environment")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		log.Fatalf("cannot connect to database: %v", err)
	}
	defer db.Close()
	fmt.Println("Connected to PostgreSQL")

	store := postgres.NewStore(db)

	h := handlers.NewHandler(store)

	router := h.Router()

	fmt.Println("Server running on http://localhost:" + cfg.Port)
	http.ListenAndServe(":"+cfg.Port, router)
}
