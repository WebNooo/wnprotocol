package client

import (
	"wnprotocol/internal/wnp"
	"wnprotocol/internal/wnp/packets/packet_test"
	"wnprotocol/internal/wnp/packets/packet_update"
	"wnprotocol/pkg/wnp/client"
)

func PacketsHandler(c *client.WNPClient) {

	packets := []wnp.ClientPacket{
		packet_test.NewClientTestPacket(c),
		packet_update.NewClientUpdatePacket(),
	}

	for _, packet := range packets {
		c.RegisterHandler(packet.GetPacketId(), packet.GetHandler())
	}

	
}