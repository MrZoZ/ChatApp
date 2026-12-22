package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"chatserver/server"
)

const addr = ":9000"

func main() {
	// ctx is cancelled on Ctrl+C or a termination signal.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := server.Run(ctx, addr); err != nil {
		log.Fatal(err)
	}
}
