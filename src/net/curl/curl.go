package curl

import (
	"unsafe"

	"solod.dev/so/c"
	"solod.dev/so/io"
	"solod.dev/so/time"
)

// NOTE: hostname must be prefixed with "http://"
func createSocket(hostname string) (*curl, error) {
	curl := curl_easy_init()
	curl_easy_setopt(curl, CURLOPT_URL, c.CString(hostname))
	curl_easy_setopt(curl, CURLOPT_CONNECT_ONLY, c.Long(1))
	curl_easy_setopt(curl, CURLOPT_CONNECTTIMEOUT, c.Long(5))
	// Ignore http_proxy / HTTP_PROXY: we want a raw TCP connection to the
	// Minecraft server, not through a proxy.
	curl_easy_setopt(curl, CURLOPT_PROXY, c.CString(""))
	curl_easy_setopt(curl, CURLOPT_NOSIGNAL, c.Long(1))

	code := curl_easy_perform(curl)
	if code != 0 {
		curl_easy_cleanup(curl)
		return nil, curlError(code)
	}
	return curl, nil
}

// Closes the socket. Does not wait for all data to be sent.
func closeSocket(curl *curl) {
	curl_easy_cleanup(curl)
}

// Returns the number of bytes read.
// Blocks until at least 1 byte is read, EOF/error occurs, or deadline passes.
func readFromSocket(curl *curl, buffer *byte, size int, deadline time.Time) (int, error) {
	for {
		var n size_t
		code := curl_easy_recv(curl, buffer, size, &n)

		if code == 0 {
			if n == 0 {
				return 0, io.EOF // Server closed connection
			}
			return int(n), nil
		}

		if code == CURLE_AGAIN {
			if err := wait_socket(curl, 0, deadline); err != nil {
				return 0, err
			}
			continue
		}

		return 0, curlError(code)
	}
}

// Blocks until all `size` bytes are written, an error occurs, or deadline passes.
func writeToSocket(curl *curl, buffer *byte, size int, deadline time.Time) (int, error) {
	total := 0

	for total < size {
		var n size_t

		code := curl_easy_send(
			curl,
			(*byte)(unsafe.Add(unsafe.Pointer(buffer), total)),
			size-total,
			&n,
		)

		switch code {
		case 0:
			total += int(n)

		case CURLE_AGAIN:
			if err := wait_socket(curl, 1, deadline); err != nil {
				return total, err
			}
			continue

		default:
			return total, curlError(code)
		}
	}

	return total, nil
}

func init() {
	curl_global_init(CURL_GLOBAL_DEFAULT)
}
