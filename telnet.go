package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

type Connection struct {
	conn net.Conn
	*bufio.Reader
	*bufio.Writer
}

func NewConnect(host string, port int, timeout time.Duration) (*Connection, error) {
	address := fmt.Sprintf("%s:%d", host, port)
	connection, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return nil, err
	}
	result := Connection{
		conn:   connection,
		Reader: bufio.NewReader(connection),
		Writer: bufio.NewWriter(connection),
	}
	return &result, nil
}

func (connection *Connection) Close() error {
	err := connection.conn.Close()
	if err != nil {
		return err
	}
	return nil
}
