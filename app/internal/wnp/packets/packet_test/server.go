package packet_test

import (
	"fmt"
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/server"
)


type ServerTestPacket struct {
	PacketId wnp.PacketId
}	

func NewServerTestPacket() *ServerTestPacket {
	return &ServerTestPacket{
		PacketId: PacketId,
	}
}

func (p *ServerTestPacket) GetPacketId() wnp.PacketId {
	return p.PacketId
}

func (p *ServerTestPacket) GetHandler() server.HandlerRequest {
	return p.Handler
}

func (p *ServerTestPacket) Handler(request *server.WNPRequest) {
	payload := TestPayload{}
	request.GetPayload(&payload)

	
	fmt.Println("[TestPacket] UUID:", request.GetMetadata().PacketUuid, "Data:", payload.Message)

	request.Send(TestPayload{Message: "Hello, Client! I received your message."})
}

func (p *ServerTestPacket) Send(payload TestPayload) error {
	fmt.Println("[TestPacket] Sending message:", payload)
	return nil
}