// examples/named-pipe-bridge/handler.go
// Example custom handler that extends the bridge with an application-specific
// method — "app.ping" — which the renderer can call to check liveness.
package main

import (
	"context"
	"time"

	"ghost-silicon/internal/ipc/jsonrpc"
)

// PingResponse is returned by the custom "app.ping" method.
type PingResponse struct {
	Pong      bool   `json:"pong"`
	Timestamp string `json:"timestamp"`
}

// RegisterCustomHandlers adds application-specific methods to srv.
func RegisterCustomHandlers(srv *jsonrpc.Server) {
	srv.Register("app.ping", jsonrpc.NoParams(handlePing))
}

func handlePing(_ context.Context) (any, error) {
	return &PingResponse{
		Pong:      true,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}, nil
}
