//go:build windows

// Package namedpipe provides the Windows named pipe transport for the
// ghost-silicon IPC bridge.  The supervisor runs a pipe server; the
// renderer adapter connects as a client.
package namedpipe

import (
	"context"
	"fmt"
	"net"

	"github.com/Microsoft/go-winio"
)

const (
	// DefaultPipeName is used when no name is configured.
	DefaultPipeName = `\\.\pipe\ghost-silicon-bridge`

	pipeBufferSize = 65536
)

// Server listens on a named pipe and accepts connections from renderer clients.
type Server struct {
	name string
	ln   net.Listener
}

// NewServer creates a Server that will listen on the given pipe name.
// Call Listen() to start accepting connections.
func NewServer(name string) *Server {
	if name == "" {
		name = DefaultPipeName
	}
	return &Server{name: name}
}

// Listen opens the named pipe and starts accepting connections.
// The returned Server is ready for Accept() calls.
func (s *Server) Listen() error {
	sd, err := currentUserDescriptor()
	if err != nil {
		return err
	}
	ln, err := winio.ListenPipe(s.name, &winio.PipeConfig{
		SecurityDescriptor: sd,
		InputBufferSize:    pipeBufferSize,
		OutputBufferSize:   pipeBufferSize,
	})
	if err != nil {
		return fmt.Errorf("namedpipe/server: listen %q: %w", s.name, err)
	}
	s.ln = ln
	return nil
}

// Accept waits for the next client connection.
func (s *Server) Accept() (net.Conn, error) {
	return s.ln.Accept()
}

// Close shuts down the listener.
func (s *Server) Close() error {
	if s.ln == nil {
		return nil
	}
	return s.ln.Close()
}

// Name returns the pipe name.
func (s *Server) Name() string { return s.name }

// Serve accepts connections in a loop until ctx is cancelled, calling handler
// for each connection in a new goroutine.
func (s *Server) Serve(ctx context.Context, handler func(net.Conn)) error {
	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()

	for {
		conn, err := s.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil // clean shutdown
			}
			return fmt.Errorf("namedpipe/server: accept: %w", err)
		}
		go handler(conn)
	}
}
