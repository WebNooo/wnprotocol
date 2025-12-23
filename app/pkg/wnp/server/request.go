package server

import (
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/io"
)


type WNPRequest struct {
	store interface{}
	packet wnp.WNPacket
	writer *io.WNPWriter
	client *WNPServerClient
}


func NewWNPRequest(writer *io.WNPWriter, client *WNPServerClient, packet wnp.WNPacket, store interface{}) *WNPRequest {
	return &WNPRequest{
		store: store,
		packet: packet,
		writer: writer,
		client: client,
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
	data, err := io.NewWNPacket(r.packet.Metadata.PacketId).Serialize(payload)
	if err != nil {
		return err
	}
	err = r.writer.Write(data)
	if err != nil {
		return err
	}
	return nil

}