package packet_test

import (
	"fmt"
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/client"
)


type ClientTestPacket struct {
	packetId wnp.PacketId
	client *client.WNPClient
}	

func NewClientTestPacket(client *client.WNPClient) *ClientTestPacket {
	return &ClientTestPacket{
		packetId: PacketId,
		client: client,
	}
}

func (p *ClientTestPacket) GetPacketId() wnp.PacketId {
	return p.packetId
}

func (p *ClientTestPacket) GetHandler() client.HandlerRequest {
	return p.handler
}


func (p *ClientTestPacket) handler(request *client.WNPRequest) {

	payload := TestPayload{}
	request.GetPayload(&payload)
	fmt.Println("[TestPacket] Received message:", payload.Message)

	request.Send(TestPayload{Message: "Hello, Server! I received your message."})

}

func (p *ClientTestPacket) Send(message string) {
	fmt.Println("[TestPacket] Sending message:", message)

	p.client.Send(p.packetId, TestPayload{Message: message})
}