package main

import (
	"log"
	"os"

	"chatserver/client"
)

const serverURL = "http://localhost:9000"

func main() {
	if len(os.Args) != 2 || os.Args[1] == "" {
		log.Fatal("usage: go run ./cmd/client <username>")
	}

	if err := client.Run(serverURL, os.Args[1]); err != nil {
		log.Fatal(err)
	}
}
