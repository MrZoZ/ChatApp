package tcp

import (
	"bufio"
	"io"
	"log"
	"net"

	"chatserver/models"
	"chatserver/protocol"
	"chatserver/server/controllers"
)

// NewSession creates a session for one connection.
func NewSession(conn net.Conn, controller *models.ChatController) *models.Session {
	return &models.Session{
		Conn:       conn,
		Client:     &models.Client{Send: make(chan string, 16)},
		Controller: controller,
	}
}

// Serve runs the session until the connection ends.
func Serve(session *models.Session) {
	defer session.Conn.Close()

	stop := make(chan struct{})
	finished := make(chan struct{})

	go func() {
		writeLoop(session, stop)
		close(finished)
	}()

	readLoop(session)
	controllers.Disconnect(session.Controller, session.Client)

	close(stop)
	<-finished
}

// readLoop reads lines, parses them and hands the frames to the controller.
func readLoop(session *models.Session) {
	scanner := bufio.NewScanner(session.Conn)

	for scanner.Scan() {
		frame, err := protocol.Parse(scanner.Text())
		if err != nil {
			log.Printf("bad frame from %s: %v", session.Conn.RemoteAddr(), err)
			continue
		}
		if err := controllers.Handle(session.Controller, session.Client, frame); err != nil {
			log.Printf("rejected frame from %s: %v", session.Conn.RemoteAddr(), err)
		}
		if frame.Kind == protocol.KindExit {
			return
		}
	}
}

// writeLoop writes every line from client.Send to the connection.
func writeLoop(session *models.Session, stop <-chan struct{}) {
	for {
		select {
		case line, ok := <-session.Client.Send:
			if !ok { // hub closed the channel: client removed or too slow
				session.Conn.Close()
				return
			}
			if _, err := io.WriteString(session.Conn, line); err != nil {
				session.Conn.Close()
				return
			}
		case <-stop:
			return
		}
	}
}
