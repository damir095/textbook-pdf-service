package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"textbook/internal/bootstrap"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := bootstrap.Run(ctx, "documents"); err != nil {
		log.Fatal(err)
	}
}
