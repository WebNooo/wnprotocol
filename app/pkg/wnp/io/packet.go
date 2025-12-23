package io

import (
	"time"
	"wnprotocol/pkg/wnp"

	"github.com/google/uuid"
	"github.com/kelindar/binary"
)

type WNPacketInstance struct {
	uuid wnp.PacketUuid
	packetId wnp.PacketId
	packetAction wnp.PacketAction
}

func NewWNPacket(packetId ...wnp.PacketId) *WNPacketInstance {
	uuid := wnp.PacketUuid(uuid.New().String())

	var id wnp.PacketId = -1

	if len(packetId) > 0 {
		id = packetId[0]
	}

	return &WNPacketInstance{
		uuid: uuid,
		packetId: id,
		packetAction: 0,
	}
}

func (p *WNPacketInstance) GetUuid() wnp.PacketUuid {
	return p.uuid
}

func (p *WNPacketInstance) SetPacketAction(action wnp.PacketAction) {
	p.packetAction = action
}

func (p *WNPacketInstance) GetPacketAction() wnp.PacketAction {
	return p.packetAction
}

func (p *WNPacketInstance) SetPacketUuid(uuid wnp.PacketUuid) {
	p.uuid = uuid
}

func (p *WNPacketInstance) GetPacketUuid() wnp.PacketUuid {
	return p.uuid
}

func (p *WNPacketInstance) Serialize(payload interface{}) ([]byte, error) {
	encoded, err := p.SerializePayload(payload)

	if err != nil {
		return nil, err
	}

	metadata := wnp.WNPacketMetadata{
		PacketId: p.packetId,
		PacketUuid: p.uuid,
		PacketLength: len(encoded),
		PacketTimestamp: time.Now(),
		PacketAction: p.packetAction,
		//PacketIsChunked: false,
		//PacketChunkSize: 0,
		//PacketChunkIndex: 0,
	}

	packet := wnp.WNPacket{
		Metadata: metadata,
		Payload: encoded,
	}

	data, err := p.SerializePayload(packet)

	if err != nil {
		return nil, err
	}

	return data, nil
}

func (p *WNPacketInstance) SerializePayload(payload interface{}) ([]byte, error) {
	encoded, err := binary.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}


func (p *WNPacketInstance) Deserialize(data []byte) (*wnp.WNPacket, error) {	
	packet := wnp.WNPacket{}
	err := binary.Unmarshal(data, &packet)
	if err != nil {
		return nil, err
	}

	p.uuid = packet.Metadata.PacketUuid
	return &packet, nil
}

func (p *WNPacketInstance) DeserializePayload(data []byte, payload interface{}) error {
	err := binary.Unmarshal(data, payload)
	if err != nil {
		return err
	}
	return nil
}

func (p *WNPacketInstance) DeserializeMetadata(data []byte) (wnp.WNPacketMetadata, error) {
	metadata := wnp.WNPacketMetadata{}
	err := binary.Unmarshal(data, &metadata)
	if err != nil {
		return wnp.WNPacketMetadata{}, err
	}
	return metadata, nil
}