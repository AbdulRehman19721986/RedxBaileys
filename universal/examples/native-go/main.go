package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	redx "github.com/AbdulRehman19721986/RedxBaileys/universal/sdk"
)

func main() {
	sessionDir := os.Getenv("REDX_SESSION_DIR")
	if sessionDir == "" {
		sessionDir = "./sessions"
	}
	client, err := redx.NewClient(context.Background(), redx.Options{
		DatabasePath: filepath.Join(sessionDir, "primary.db"),
	}, func(event redx.Event) {
		log.Printf("WhatsApp event: %s %s", event.Name, event.Data)
	})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	if err = client.Connect(); err != nil {
		log.Fatal(err)
	}
	log.Printf("session status: %+v", client.Status())

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = ctx // reserved for graceful operations added to the public SDK
}
