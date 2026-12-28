package namedpipe

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestIndependentConnectionsAndShutdown(t *testing.T) {
	server := NewServer(DefaultPipeName + "-" + uuid.NewString())
	if err := server.Listen(); err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- server.Serve(ctx, func(conn net.Conn) {
			defer conn.Close()
			_, _ = io.Copy(conn, conn)
		})
	}()

	// Keep both connections open. Each must receive only its own data.
	var clients [2]net.Conn
	for i := range clients {
		conn, err := Client(server.Name(), 3*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		clients[i] = conn
		if _, err := conn.Write([]byte{byte(i)}); err != nil {
			t.Fatal(err)
		}
	}
	for i, conn := range clients {
		var reply [1]byte
		if _, err := io.ReadFull(conn, reply[:]); err != nil || reply[0] != byte(i) {
			t.Fatalf("client %d received %v, err %v", i, reply, err)
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancellation did not unblock Accept")
	}
}
