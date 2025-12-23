package wnp

import (
	"wnprotocol/internal/wnp/packets/packet_test"
	"wnprotocol/internal/wnp/packets/packet_update"
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/client"
)

type RequestStore struct {
	UserId string
}

type PacketList struct {
	Test packet_test.ServerTestPacket
	Update packet_update.ServerUpdatePacket
}

type ClientPacket interface {
	GetPacketId() wnp.PacketId
	GetHandler() client.HandlerRequest
}

