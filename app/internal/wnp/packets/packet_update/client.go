package packet_update

import (
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/client"
)


type ClientUpdatePacket struct {
	PacketId wnp.PacketId
}	

func NewClientUpdatePacket() *ClientUpdatePacket {
	return &ClientUpdatePacket{
		PacketId: packetId,
	}
}

func (p *ClientUpdatePacket) GetPacketId() wnp.PacketId {
	return p.PacketId
}

func (p *ClientUpdatePacket) GetHandler() client.HandlerRequest {
	return p.Handler
}

func (p *ClientUpdatePacket) Handler(request *client.WNPRequest) {
}