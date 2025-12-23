package io

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net"
	"sync"
	"wnprotocol/pkg/wnp"
)

type PacketHandler func(packet *wnp.WNPacket) error

type ReaderCallbacks struct {
	OnMetadataRead func(metadata wnp.WNPacketMetadata) error
	OnPacketRead func(packet *wnp.WNPacket) error
}

type WNPReader struct {
	loop int
	readLength int
	connection net.Conn
	chunkSize int
	bufioReader *bufio.Reader
}

var EOF = errors.New("EOF")

var bufferPool = sync.Pool{
	New: func() interface{} {
		return bytes.NewBuffer(make([]byte, 0, 8192))
	},
}

var packetInstancePool = sync.Pool{
	New: func() interface{} {
		return NewWNPacket(wnp.PacketId(0))
	},
}

func NewWNPReader(connection net.Conn) *WNPReader {
	return &WNPReader{
		loop: 0,
		readLength: 0,
		connection: connection,
		chunkSize: 8192,
		bufioReader: bufio.NewReader(connection),
	}
}

func (r *WNPReader) ReadBytes() (int, []byte, error) {
	chunk := make([]byte, r.chunkSize)
	//read bytes from buffer
	length, err :=  r.bufioReader.Read(chunk)
	if err != nil {
		return length, nil, err
	}

	return length, chunk[:length], nil
}


//TOTO: make reader of parts the packet by packe id with flag is chunked

func (r *WNPReader) Read(handler PacketHandler) error { 
	
		r.loop = 0
		r.readLength = 0

		packet  := packetInstancePool.Get().(*WNPacketInstance)
		defer packetInstancePool.Put(packet)

		metadata := wnp.WNPacketMetadata{}

		buffer := bufferPool.Get().(*bytes.Buffer)
		buffer.Reset()
		defer bufferPool.Put(buffer)

		for {
			//read bytes
			length, chunk, err := r.ReadBytes()

			if err != nil {
				return err
			}

			// If we read 0 bytes, it means connection is closed
			if length == 0 {
				return fmt.Errorf("connection closed")
			}

			//write bytes to buffer
			buffer.Write(chunk)

			//increment read length
			r.readLength += length

			//first loop read metadata packet
			if r.loop == 0 {
				//deserialize metadata packet
				metadata, err = packet.DeserializeMetadata(buffer.Bytes())

				if err != nil {
					// Нужно прочитать больше данных перед следующей попыткой
					if buffer.Len() < 256 { // Минимальный размер для метаданных
						continue
					}
					// Если уже достаточно данных, но ошибка - это проблема
					return fmt.Errorf("failed to deserialize metadata: %w", err)
				}
			}

			//increment loop
			r.loop += 1
			//check if we have read all the data
			if  r.readLength < metadata.PacketLength {
				continue
			}else{
				//deserialize packet
				data, err := packet.Deserialize(buffer.Bytes())
				if err != nil {
					return err
				}
				if data.Metadata.PacketId < 0 {
					return fmt.Errorf("invalid packet id: %d", data.Metadata.PacketId)
				}
				err = handler(data)
				if err != nil {
					return err
				}
				break
			}
		}
	return nil
}