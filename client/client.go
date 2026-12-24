package client

import (
	"bufio"
	"errors"
	"io"
	"net"
	"os"

	"chatserver/models"
	"chatserver/protocol"
)

func Run(addr, user string) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := send(conn, models.Frame{Kind: protocol.KindJoin, User: user}); err != nil {
		return err
	}

	done := make(chan error, 2)
	go func() { done <- receive(conn, os.Stdout) }()
	go func() { done <- readInput(os.Stdin, conn, user) }()

	return <-done
}

func send(conn net.Conn, frame models.Frame) error {
	_, err := io.WriteString(conn, protocol.Encode(frame))
	return err
}

func receive(conn net.Conn, out io.Writer) error {
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		frame, err := protocol.Parse(scanner.Text())
		if err != nil {
			continue
		}
		show(out, frame)
	}
	return errors.New("disconnected from server")
}
