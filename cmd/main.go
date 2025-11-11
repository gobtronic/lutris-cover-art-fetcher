package main

import (
	"database/sql"
	"os"

	"github.com/gobtronic/lutris-cover-art-fetcher/internal/adapter/lutris"

	"github.com/charmbracelet/log"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	log.SetReportTimestamp(false)
	godotenv.Load()
	sdbAPIKey := os.Getenv("SGDB_API_KEY")
	if sdbAPIKey == "" {
		log.Fatal("Please set the SGDB_API_KEY environment variable with your StreamGridDB API key")
	}

	lutrisPaths, err := lutris.BuildPaths()
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("sqlite3", lutrisPaths.DBFilePath)
	if err != nil {
		log.Fatal(err)
	}
	lutrisGameRepo := lutris.NewGameRepository(db)
	lutrisGameRepo.ListGames()
}
