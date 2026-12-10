package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"phdsoftware/internal/config"
	"phdsoftware/internal/database"
	"phdsoftware/internal/httpapi"
	"phdsoftware/internal/migrate"
	"phdsoftware/internal/seed"

	"gorm.io/gorm"
)

func main() {
	cfg := config.FromEnv()
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("upload dir: %v", err)
	}
	db, err := connectRetry(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if err := migrate.Up(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := seed.Run(db); err != nil {
		log.Fatalf("seed: %v", err)
	}
	srv := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           httpapi.New(db, cfg),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("api listening on :%s", cfg.APIPort)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func connectRetry(url string) (*gorm.DB, error) {
	var db *gorm.DB
	var err error
	for i := 0; i < 30; i++ {
		db, err = database.Connect(url)
		if err == nil {
			return db, nil
		}
		log.Printf("waiting for database: %v", err)
		time.Sleep(time.Second)
	}
	return nil, err
}
