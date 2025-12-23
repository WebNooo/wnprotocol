package server

import (
	"fmt"
	"wnprotocol/pkg/wnp/server"
)



func Server() {
	srv := server.NewWNPServer(server.WNPServerOptions{
		Hostname: "0.0.0.0",
		Port: "8080",
	})

	PacketsHandler(srv)

	srv.OnConnect(func(client *server.WNPServerClient) {
		fmt.Println("Client connected", client.GetId())
	})

	srv.OnDisconnect(func(client *server.WNPServerClient) {
		fmt.Println("Client disconnected", client.GetId())
	})


	srv.Start()
}