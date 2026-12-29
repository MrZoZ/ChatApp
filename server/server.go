package server

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"time"
)

const shutdownTimeout = 15 * time.Second

// Run wires everything together and serves until ctx is done.
func Run(ctx context.Context, addr string) error {
	chatHub := NewHub()

	hubCtx, stopHub := context.WithCancel(context.Background())
	hubDone := make(chan struct{})
	go func() {
		RunHub(hubCtx, chatHub)
		close(hubDone)
	}()
	defer func() {
		stopHub()
		<-hubDone
		log.Println("server stopped")
	}()

	httpServer := &http.Server{
		Addr:              addr,
		Handler:           Routes(NewController(NewService(chatHub))),
		ReadHeaderTimeout: 5 * time.Second,
		// Request contexts end with ctx, which closes the open event streams.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	shutdownDone := make(chan error, 1)
	go func() {
		<-ctx.Done()
		timeout, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		shutdownDone <- httpServer.Shutdown(timeout)
	}()

	log.Printf("chat server listening on %s", addr)
	if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	// Wait for the handlers to finish before the hub stops.
	return <-shutdownDone
}
