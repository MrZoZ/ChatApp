package main

import (
	"log"

	"chatserver/server"
)

const addr = ":9000"

func main() {
	log.Fatal(server.Run(addr))
}
