package client

import (
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/io"
)

type WNPRequest struct {
	writer *io.WNPWriter
	packet *wnp.WNPacket
}

func NewWNPRequest(writer *io.WNPWriter, packet *wnp.WNPacket) *WNPRequest {
	return &WNPRequest{
		writer: writer,
		packet: packet,
	}
}

func (r *WNPRequest) GetMetadata() wnp.WNPacketMetadata {
	return r.packet.Metadata
}

func (r *WNPRequest) GetPayload(payload interface{}) error {
	err := io.NewWNPacket().DeserializePayload(r.packet.Payload, payload)
	if err != nil {
		return err
	}
	return nil
}

func (r *WNPRequest) Send(payload interface{}) error {

	packet := io.NewWNPacket(r.packet.Metadata.PacketId)
	packet.SetPacketAction(r.packet.Metadata.PacketAction)
	packet.SetPacketUuid(r.packet.Metadata.PacketUuid)

	
	data, err := packet.Serialize(payload)
	if err != nil {
		return err
	}
	
	err = r.writer.Write(data)
	if err != nil {
		return err
	}
	return nil



}