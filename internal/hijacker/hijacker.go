package hijacker

import (
	"errors"
	"net"
	"net/http"
)

// HijackForConnect extracts the underlying TCP connection from the ResponseWriter
// and sends the "HTTP/1.1 200 Connection established" response required for HTTPS
// CONNECT tunneling. The bufio.ReadWriter is used to ensure the response is flushed
// before handing off the raw connection.
// This is necessary for handling CONNECT requests in HTTPS proxying.
func HijackForConnect(w http.ResponseWriter) (net.Conn, error) {
	if w == nil {
		return nil, errors.New("nil writer")
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("hijacking not supported")
	}

	// Hijack the connection; we get the raw conn and a buffered rw for writing response.
	clientConn, bufrw, err := hijacker.Hijack()
	if err != nil {
		return nil, err
	}

	// Send the required response for CONNECT method before tunneling starts.
	// This must be done manually after hijacking.
	if _, err := bufrw.WriteString("HTTP/1.1 200 Connection established\r\n\r\n"); err != nil {
		clientConn.Close()
		return nil, err
	}
	if err := bufrw.Flush(); err != nil {
		clientConn.Close()
		return nil, err
	}

	return clientConn, nil
}
