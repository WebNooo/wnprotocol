package packet_update

import "wnprotocol/pkg/wnp"

var packetId wnp.PacketId = 2

type UpdatePayload struct {
	Message string
}