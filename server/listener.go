package server

import (
	"context"
	"errors"
	"log"
	"net"
	"sync"

	servermodels "chatserver/models/server"
)

// Listen accepts connections until ctx is done, then waits for every session to finish.
func Listen(ctx context.Context, listener *servermodels.Listener) error {
	netListener, err := net.Listen("tcp", listener.Addr)
	if err != nil {
		return err
	}

	// Closing the listener makes Accept return, which ends the loop below.
	go func() {
		<-ctx.Done()
		netListener.Close()
	}()

	var sessions sync.WaitGroup

	for {
		conn, err := netListener.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				break
			}
			log.Printf("accept error: %v", err)
			continue
		}

		sessions.Add(1)
		go func() {
			defer sessions.Done()
			serveConn(ctx, conn, listener.Controller)
		}()
	}

	sessions.Wait()
	return nil
}

// serveConn runs one session and closes its connection when ctx is done.
func serveConn(ctx context.Context, conn net.Conn, controller *servermodels.Controller) {
	finished := make(chan struct{})
	defer close(finished)

	go func() {
		select {
		case <-ctx.Done():
			conn.Close()
		case <-finished:
		}
	}()

	Serve(NewSession(conn, controller))
}
