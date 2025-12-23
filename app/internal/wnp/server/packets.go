package server

import (
	"wnprotocol/internal/wnp/packets/packet_test"
	"wnprotocol/internal/wnp/packets/packet_update"
	"wnprotocol/pkg/wnp/server"
)


func PacketsHandler(s *server.WNPServer) {
	packets := []server.ServerPacket{
		packet_test.NewServerTestPacket(),
		packet_update.NewServerUpdatePacket(),
	}

	s.RegisterPackets(packets)
}