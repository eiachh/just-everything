package transfer

import (
	"io"
	"net"
)

// Pipe copies data from src to dst until EOF or error, then closes both connections.
// This is used for tunneling HTTPS connections.
// (Legacy/simple; PipeWithStats preferred for logged tunnels.)
func Pipe(src, dst net.Conn) {
	defer src.Close()
	defer dst.Close()
	io.Copy(dst, src)
}

// PipeWithStats copies data from src to dst (until EOF/error), auto-closes both,
// and returns bytes copied + err. This enables stats gathering (bytesUp/Down)
// for proper tunnel logging on close in connect.go (without altering core Pipe).
// Errors are typically non-fatal in proxy (e.g., client/server close).
func PipeWithStats(src, dst net.Conn) (int64, error) {
	defer src.Close()
	defer dst.Close()
	return io.Copy(dst, src)
}
