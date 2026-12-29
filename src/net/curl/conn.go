package curl

import (
	"unsafe"

	"solod.dev/so/c"
	"solod.dev/so/errors"
	"solod.dev/so/time"
)

var ErrTimeout = errors.New("operation timed out")
var ErrConnectionClosed = errors.New("connection closed")
var ErrWaitFail = errors.New("socket wait failed")

func (conn *Conn) SetReadDeadline(deadline time.Time)  { conn.rDeadline = deadline }
func (conn *Conn) SetWriteDeadline(deadline time.Time) { conn.wDeadline = deadline }

// Read can return (0,nil) if there is nothing to be read.
// Read never blocks.
func (conn *Conn) Read(b []byte) (int, error) {
	if conn.closed { // already errored.
		return 0, conn.err
	}
	if len(b) == 0 {
		return 0, nil
	}
	n, err := readFromSocket(conn.sock, unsafe.SliceData(b), len(b), conn.rDeadline)
	if err != nil {
		// A deadline expiring is not fatal: the handshake retries with a new
		// deadline on the next frame. Only real errors kill the connection.
		if err != ErrTimeout {
			conn.Close()
			conn.err = err
		}
		return n, err
	}
	if n != 0 {
		return n, nil
	}
	return 0, nil
}

// Write blocks until all bytes from the buffer have been written,
// or deadline has passed.
func (conn *Conn) Write(b []byte) (int, error) {
	if conn.closed { // already errored.
		return 0, conn.err
	}

	n, err := writeToSocket(conn.sock, &b[0], len(b), conn.wDeadline)
	if err != nil && err != ErrTimeout {
		conn.Close()
		conn.err = err
	}
	return n, err
}

// Free Closes the connection and frees memory.
func (conn *Conn) Close() {
	if conn.closed {
		return
	}
	conn.closed = true
	closeSocket(conn.sock)
}

// Conn is a TCP client connection.
type Conn struct {
	closed               bool
	err                  error
	sock                 *curl
	rDeadline, wDeadline time.Time
}

// Dial dials the connection with a default timeout.
func Dial(host string) (Conn, error) {
	host = "http://" + host
	conn := Conn{}
	conn.sock, conn.err = createSocket(host)
	return conn, conn.err
}

// Waits for the active socket on `curl` to become readable (forWrite == 0)
// or writable (forWrite == 1) until deadline passes.
func wait_socket(curl *curl, forWrite c.Int, deadline time.Time) error {
	var timeoutMs int64 = -1
	if !deadline.IsZero() {
		rem := time.Until(deadline)
		if rem <= 0 {
			return ErrTimeout
		}
		// Round up partial milliseconds so select() doesn't get 0ms and busy-spin
		timeoutMs = int64((rem + time.Millisecond - 1) / time.Millisecond)
	}

	rc := curl_wait_socket(curl, forWrite, timeoutMs)
	if rc == 1 {
		return nil
	}
	if rc == 0 {
		return ErrTimeout
	}
	return ErrWaitFail
}
