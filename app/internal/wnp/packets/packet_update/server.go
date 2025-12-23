package packet_update

import (
	"fmt"
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/server"
)


type ServerUpdatePacket struct {
	PacketId wnp.PacketId
}	

func NewServerUpdatePacket() *ServerUpdatePacket {
	return &ServerUpdatePacket{
		PacketId: packetId,
	}
}

func (p *ServerUpdatePacket) GetPacketId() wnp.PacketId {
	return p.PacketId
}

func (p *ServerUpdatePacket) GetHandler() server.HandlerRequest {
	return p.Handler
}

func (p *ServerUpdatePacket) Handler(request *server.WNPRequest) {
	payload := UpdatePayload{}
	request.GetPayload(&payload)

	
	fmt.Println("[TestPacket] UUID:", request.GetMetadata().PacketUuid, "Data:", payload.Message)
}

func (p *ServerUpdatePacket) Send(payload interface{}) error {
	fmt.Println("[TestPacket] Sending message:", payload)
	return nil
}