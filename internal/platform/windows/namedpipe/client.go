//go:build windows

package namedpipe

import (
	"net"
	"time"

	"github.com/Microsoft/go-winio"
)

// Client connects to a named pipe, waiting up to timeout if it is busy.
func Client(name string, timeout time.Duration) (net.Conn, error) {
	return winio.DialPipe(name, &timeout)
}
