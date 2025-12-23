package client

import (
	"errors"
	"fmt"
	io2 "io"
	"net"
	"sync"
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/io"
)

/*
	WNPClient is the client for the WNP protocol.
	It is responsible for handling the WNP protocol requests and responses.
	It is responsible for the client-side of the WNP protocol.
*/

type HandlerRequest = func(request *WNPRequest)

type WNPClientOptions struct {
	Hostname string
	Port string
}

type WNPClient struct {
	options WNPClientOptions
	connection *net.Conn
	handlers map[wnp.PacketId]HandlerRequest
	handlersMutex sync.Mutex
	writer *io.WNPWriter
}

func NewWNPClient(options WNPClientOptions) *WNPClient {
	return &WNPClient{
		options: options,

		connection: nil,

		handlers: make(map[wnp.PacketId]HandlerRequest),
		handlersMutex: sync.Mutex{},
		writer: nil,

	}
}

func (c *WNPClient) Connect() error {
	conn, err := net.Dial("tcp", net.JoinHostPort(c.options.Hostname, c.options.Port))
	if err != nil {
		return err
	}
	c.connection = &conn
	c.writer = io.NewWNPWriter(conn)

	fmt.Println("Connected to server")
	return nil
}

func (c *WNPClient) RegisterHandler(packetId wnp.PacketId, handler HandlerRequest) {
	c.handlersMutex.Lock()
	defer c.handlersMutex.Unlock()


	c.handlers[packetId] = handler
}

func (c *WNPClient) Send(packetId wnp.PacketId, payload interface{}) error {
	packet, err := io.NewWNPacket(packetId).Serialize(payload)

	if err != nil {
		return err
	}

	err = c.writer.Write(packet)
	if err != nil {
		return err
	}
	
	return nil
}

func (c *WNPClient) Listen() error {
	reader := io.NewWNPReader(*c.connection)
	for {
		err := reader.Read(func(packet *wnp.WNPacket) error {
			request := NewWNPRequest(c.writer, packet)
			handler, ok := c.handlers[packet.Metadata.PacketId]
			if !ok {
				return fmt.Errorf("handler not found for packet id: %d", packet.Metadata.PacketId)
			}
			go handler(request)
			return nil
		})

		if errors.Is(err, io2.EOF) {
			return errors.New("Server closed connection")
		}
	}
}