package io

import (
	"bufio"
	"net"
	"sync"
)


type WNPWriter struct {
	connection net.Conn
	bufioWriter *bufio.Writer
	mu sync.Mutex
}

func NewWNPWriter(connection net.Conn) *WNPWriter {
	return &WNPWriter{
		connection: connection,
		bufioWriter: bufio.NewWriter(connection),
		mu: sync.Mutex{},
	}
}


func (w *WNPWriter) Write(data []byte) error {
	w.mu.Lock()
	_, err := w.bufioWriter.Write(data)
	if err != nil {
 		w.mu.Unlock()
		return err
	}

	err = w.bufioWriter.Flush()
	 w.mu.Unlock()

	if err != nil {
		return err
	}
	return nil
}