package client

import (
	"bufio"
	"fmt"
	"io"
	"net"

	"chatserver/models"
	"chatserver/protocol"
)

func readInput(in io.Reader, conn net.Conn, user string) error {
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		text := scanner.Text()
		if text == "/quit" {
			break
		}
		if text == "" {
			continue
		}
		if err := send(conn, models.Frame{Kind: protocol.KindMsg, User: user, Text: text}); err != nil {
			return err
		}
	}
	return send(conn, models.Frame{Kind: protocol.KindExit, User: user})
}

func show(out io.Writer, frame models.Frame) {
	switch frame.Kind {
	case protocol.KindJoin:
		fmt.Fprintf(out, "* %s joined\n", frame.User)
	case protocol.KindMsg:
		fmt.Fprintf(out, "%s: %s\n", frame.User, frame.Text)
	case protocol.KindExit:
		fmt.Fprintf(out, "* %s left\n", frame.User)
	}
}
