package wnp

import (
	"time"
)


type PacketId int // id packet
type PacketUuid string // uuid of the packet
type PacketType int // type of the packet
type PacketAction int // action of the packet

type WNPacketMetadata struct {
	PacketId PacketId
	PacketUuid PacketUuid
	PacketLength int
	PacketAction PacketAction
	PacketTimestamp time.Time
	//PacketIsChunked bool
	//PacketChunkSize int
	//PacketChunkIndex int
}


type WNPacket struct {
	Metadata WNPacketMetadata
	Payload []byte
}

type WNPMessage struct {
	PacketId PacketId
	Payload interface{}
}

