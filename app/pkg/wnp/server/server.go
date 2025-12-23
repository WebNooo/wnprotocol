package server

import (
	"maps"
	"fmt"
	"net"
	"sync"
	"wnprotocol/pkg/wnp"
)

/*
	WNPServer is the server for the WNP protocol.
	It is responsible for handling the WNP protocol requests and responses.
	It is responsible for the server-side of the WNP protocol.
*/

type HandlerRequest = func(request *WNPRequest)
type WNPServerOnConnectCallback func(client *WNPServerClient)
type WNPServerOnDisconnectCallback func(client *WNPServerClient)

type ServerPacket interface {
	GetPacketId() wnp.PacketId
	GetHandler() HandlerRequest
	//Send(payload interface{}) error
}

type WNPServerOptions struct {
	Hostname string
	Port string
}

type WNPServer struct {
	onConnectCallback WNPServerOnConnectCallback
	onDisconnectCallback WNPServerOnDisconnectCallback
	options WNPServerOptions
	clients map[string]*WNPServerClient
	clientsMutex sync.Mutex
	packets map[wnp.PacketId]ServerPacket
	packetsMutex sync.Mutex
}

// NewWNPServer is a function that creates a new WNPServer
func NewWNPServer(options WNPServerOptions) *WNPServer {
	return &WNPServer{
		options: options,
		onConnectCallback: nil,
		onDisconnectCallback: nil,
		clients: make(map[string]*WNPServerClient),
		clientsMutex: sync.Mutex{},
		packets: make(map[wnp.PacketId]ServerPacket),
		packetsMutex: sync.Mutex{},
	}
}


// OnConnect is a callback that is called when a new connection is established
func (s *WNPServer) OnConnect(callback WNPServerOnConnectCallback) {
	s.onConnectCallback = callback
}

// OnDisconnect is a callback that is called when a connection is closed
func (s *WNPServer) OnDisconnect(callback WNPServerOnDisconnectCallback) {
	s.onDisconnectCallback = callback
}

// GetClients is a function that returns the clients map
func (s *WNPServer) GetClients() map[string]*WNPServerClient {
	s.clientsMutex.Lock()
	defer s.clientsMutex.Unlock()
	clientsCopy := make(map[string]*WNPServerClient, len(s.clients))
	maps.Copy(clientsCopy, s.clients)
	return clientsCopy
}

// GetClient is a function that returns a client by id
func (s *WNPServer) GetClient(id string) (*WNPServerClient, bool) {
	s.clientsMutex.Lock()
	defer s.clientsMutex.Unlock()
	client, ok := s.clients[id]
	return client, ok
}

// AddClient is a function that adds a client to the clients map
func (s *WNPServer) AddClient(client *WNPServerClient) {
	s.clientsMutex.Lock()
	defer s.clientsMutex.Unlock()
	s.clients[client.GetId()] = client
}

// RemoveClient is a function that removes a client from the clients map
func (s *WNPServer) RemoveClient(id string) {
	s.clientsMutex.Lock()
	defer s.clientsMutex.Unlock()
	delete(s.clients, id)
}

// RegisterHandler is a function that registers a handler by packet id
func (s *WNPServer) RegisterPacket(packet ServerPacket) {
	s.packetsMutex.Lock()
	defer s.packetsMutex.Unlock()

	_, ok := s.packets[packet.GetPacketId()]
	if ok {
		 panic(fmt.Errorf("handler already registered for packet id: %d", packet.GetPacketId()))
	}
	s.packets[packet.GetPacketId()] = packet
}

func (s *WNPServer) RegisterPackets(packets []ServerPacket) {
	s.packetsMutex.Lock()
	defer s.packetsMutex.Unlock()
	for _, packet := range packets {
		_, ok := s.packets[packet.GetPacketId()]
		if ok {
			panic(fmt.Errorf("handler already registered for packet id: %d", packet.GetPacketId()))
		}
		s.packets[packet.GetPacketId()] = packet
	}
}

func (s *WNPServer) UnregisterHandler(packetId wnp.PacketId) {
	s.packetsMutex.Lock()
	defer s.packetsMutex.Unlock()
	delete(s.packets, packetId)
}

// GetHandler is a function that returns a handler by packet id
func (s *WNPServer) GetPacket(packetId wnp.PacketId) ServerPacket{
	s.packetsMutex.Lock()
	defer s.packetsMutex.Unlock()
	packet, ok := s.packets[packetId]

	if !ok {
		panic(fmt.Errorf("handler not found for packet id: %d", packetId))
	}

	return packet
}

// listen is a function that listens for new connections
func (s *WNPServer) listen() {
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%s", s.options.Hostname, s.options.Port))
	if err != nil {
		return
	}

	defer func() {
		listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go s.handleConnection(conn)
	}
}

// handleConnection is a function that handles a new connection
func (s *WNPServer) handleConnection(conn net.Conn) {

	client := NewWNPServerClient(WNPServerClientOptions{
		connection: conn,
	})

	// Call the onConnect callback
	if s.onConnectCallback != nil {
		s.onConnectCallback(client)
	}
	
	// Call the onClose callback
	client.OnClose(func() {
		s.handleDisconnect(client)
	})

	// Add the client to the clients map
	s.AddClient(client)

	// Listen for packets from the client
	go client.Listen(s.packets)
}

// handleDisconnect is a function that handles a disconnect
func (s *WNPServer) handleDisconnect(client *WNPServerClient) {
	if s.onDisconnectCallback != nil {
		s.onDisconnectCallback(client)
	}

	// Remove the client from the clients map
	s.RemoveClient(client.GetId())
}

func (s *WNPServer) Broadcast(message wnp.WNPMessage) {
	s.clientsMutex.Lock()
	clients := make([]*WNPServerClient, 0, len(s.clients))
	for _, client := range s.clients {
		clients = append(clients, client)
	}
	s.clientsMutex.Unlock()

	// Отправляем без блокировки
	for _, client := range clients {
		client.Send(message.PacketId, message.Payload)
	}
}

func (s *WNPServer) Send(client *WNPServerClient, message wnp.WNPMessage) {
	s.clientsMutex.Lock()
	defer s.clientsMutex.Unlock()
	client.Send(message.PacketId, message.Payload)
}

// Start is a function that starts the server
func (s *WNPServer) Start() {
	go s.listen()
}