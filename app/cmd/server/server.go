package main

import (
	"wnprotocol/internal/wnp/server"
)

func main() {
	server.Server()
	select {}
}