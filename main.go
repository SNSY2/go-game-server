package main

import (
	"log"

	"game-server/internal/server"
)

func main() {
	s := server.New(":8080")
	log.Fatal(s.Run())
}
