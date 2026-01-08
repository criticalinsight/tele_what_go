package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"tele_what_go/internal/bridge"

	"github.com/joho/godotenv"
)

func main() {
	// Load Env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system env")
	}

	tgAppIDStr := os.Getenv("TELEGRAM_API_ID")
	tgAppHash := os.Getenv("TELEGRAM_API_HASH")

	if tgAppIDStr == "" || tgAppHash == "" {
		log.Fatal("TELEGRAM_API_ID and TELEGRAM_API_HASH must be set")
	}

	tgAppID, _ := strconv.Atoi(tgAppIDStr)

	// Init Bridge
	app := bridge.New(bridge.Config{
		TGAppID:    tgAppID,
		TGAppHash:  tgAppHash,
		WADatabase: "tele_what.db",
	})

	ctx := context.Background()

	log.Println("Starting TeleWhat Bridge (Refactored)...")
	if err := app.Start(ctx); err != nil {
		log.Fatal("Bridge Start Failed:", err)
	}

	// Wait for Signal
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("Shutting down...")
	app.Stop()
}
