package net

import (
	_ "mbc/dbg"
	"mbc/net/curl"
	"unsafe"

	"solod.dev/so/c"
	"solod.dev/so/errors"
)

var ErrConnectionClosed = errors.New("Connection closed.")

// Read can return (0,nil) if there is nothing to be read.
// Read never blocks.
func (conn *Conn) Read(b []byte) (int, error) {
	c.Raw(`TracyCZoneN(ctx,"Conn.Read",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	if conn.closed { // already errored.
		return 0, conn.err
	}
	if len(b) == 0 {
		return 0, nil
	}
	n, err := curl.ReadFromSocket(conn.sock, unsafe.SliceData(b), len(b))
	if err != nil {
		conn.Close()
		conn.err = err
		return n, err
	}
	if n != 0 {
		return n, nil
	}
	return 0, nil
}

// Write blocks until all bytes from the buffer have been written.
func (conn *Conn) Write(b []byte) (int, error) {
	c.Raw(`TracyCZoneN(ctx,"Conn.Write",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	if conn.closed { // already errored.
		return 0, conn.err
	}

	n, err := curl.WriteToSocket(conn.sock, &b[0], len(b))
	if err != nil {
		conn.Close()
	}
	return n, err
}

// Free Closes the connection and frees memory.
func (conn *Conn) Close() {
	if conn.closed {
		return
	}
	conn.closed = true
	curl.CloseSocket(conn.sock)
}

// Conn is a TCP client connection.
type Conn struct {
	closed bool
	err    error
	sock   *curl.CURL
}

// Dial dials the connection with a default timeout.
func Dial(host string) (Conn, error) {
	host = "http://" + host
	conn := Conn{}
	conn.sock, conn.err = curl.CreateSocket(host)
	return conn, conn.err
}
