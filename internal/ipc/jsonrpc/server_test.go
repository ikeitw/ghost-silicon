package jsonrpc

import (
	"context"
	"net"
	"testing"
	"time"

	"ghost-silicon/internal/telemetry/logging"
)

func TestCancelInterruptsPartialRequest(t *testing.T) {
	client, conn := net.Pipe()
	defer client.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		NewServer(logging.Nop()).ServeConn(ctx, conn)
	}()
	// Send only one byte of the length prefix so the server blocks in Read.
	if _, err := client.Write([]byte{0}); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop reading after cancellation")
	}
}
