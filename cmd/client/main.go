package main

import (
	"log"
	"os"
	"strings"

	"chatserver/client"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] == "" || strings.Contains(os.Args[1], "|") {
		log.Fatal("usage: go run ./cmd/client <username>")
	}

	if err := client.Run("localhost:9000", os.Args[1]); err != nil {
		log.Fatal(err)
	}
}
