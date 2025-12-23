package server

import (
	"fmt"
	"net"
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/io"

	"github.com/google/uuid"
)

/*
	WNPServerClient is the client for the WNP protocol.
	It is responsible for handling the WNP protocol requests and responses.
	It is responsible for the server-side of the WNP protocol.
*/

// Callback for when the client is closed
type WNPServerClientOnCloseCallback func()

// Options for the WNPServerClient
type WNPServerClientOptions struct {
	connection net.Conn
	onCloseCallback WNPServerClientOnCloseCallback
}

type WNPServerClient struct {
	id string
	connection net.Conn
	onCloseCallback WNPServerClientOnCloseCallback
	writer *io.WNPWriter
}

// Create a new WNPServerClient
func NewWNPServerClient(options WNPServerClientOptions) *WNPServerClient {
	id := uuid.New().String()

	return &WNPServerClient{
		id: id,
		connection: options.connection,
		onCloseCallback: options.onCloseCallback,
		writer: io.NewWNPWriter(options.connection),
	}
}

// Set the on close callback
func (c *WNPServerClient) OnClose(callback WNPServerClientOnCloseCallback) {
	c.onCloseCallback = callback
}

// Get the client id
func (c *WNPServerClient) GetId() string {
	return c.id
}

// Send a packet to the client
func (c *WNPServerClient) Send(packetId wnp.PacketId, payload interface{}) error {
	packet := io.NewWNPacket(packetId)
	data, err := packet.Serialize(payload)
	if err != nil {
		return err
	}

	err = c.writer.Write(data)
	if err != nil {
		return err
	}

	return nil	
}



// Listen for packets from the client
func (c *WNPServerClient) Listen(packets map[wnp.PacketId]ServerPacket) {
	defer c.disconnect()
	reader := io.NewWNPReader(c.connection)
	for {
		err := reader.Read(func(packet *wnp.WNPacket) error {
			request := NewWNPRequest(c.writer, c, *packet, nil)

			p, ok := packets[packet.Metadata.PacketId]
			if !ok {
				return fmt.Errorf("handler not found for packet id: %d", packet.Metadata.PacketId)
			}
			go p.GetHandler()(request)
			return nil
		
		})

fmt.Println("Error listening: ", err)


		if err != nil {
			break
		}
	}
}

func (c *WNPServerClient) disconnect() {
	c.connection.Close()
	if c.onCloseCallback != nil {
		c.onCloseCallback()
	}
}