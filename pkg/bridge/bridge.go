// Package bridge serves profile-backed JSON-RPC requests over the session pipe.
package bridge

import (
	"encoding/json"
	"fmt"
	"sync/atomic"

	"ghost-silicon/internal/ipc/jsonrpc"
	"ghost-silicon/internal/ipc/messages"
	"ghost-silicon/internal/telemetry/audit"
	"ghost-silicon/internal/telemetry/logging"
	"ghost-silicon/pkg/identity"
)

// Bridge provides profile-backed responses to all renderer IPC requests.
// One Bridge is created per active session.
type Bridge struct {
	profile   atomic.Pointer[identity.Profile]
	sessionID string
	log       *logging.Logger
	auditor   *audit.Logger
}

// New creates a Bridge backed by the given profile and session.
func New(
	profile *identity.Profile,
	sessionID string,
	log *logging.Logger,
	auditor *audit.Logger,
) *Bridge {
	b := &Bridge{
		sessionID: sessionID,
		log:       log.WithComponent("bridge"),
		auditor:   auditor,
	}
	b.profile.Store(profile)
	return b
}

// Register mounts all bridge handlers onto the JSON-RPC server.
func (b *Bridge) Register(srv *jsonrpc.Server) {
	srv.Register(messages.MethodHardwareGetCPUCores, jsonrpc.NoParams(b.handleGetCPUCores))
	srv.Register(messages.MethodHardwareGetRAM, jsonrpc.NoParams(b.handleGetRAM))
	srv.Register(messages.MethodHardwareGetGPU, jsonrpc.NoParams(b.handleGetGPU))
	srv.Register(messages.MethodNavigatorGetProfile, jsonrpc.NoParams(b.handleGetNavigator))
	srv.Register(messages.MethodScreenGetProfile, jsonrpc.NoParams(b.handleGetScreen))
	srv.Register(messages.MethodNoiseGetCanvasSeed, jsonrpc.NoParams(b.handleGetCanvasSeed))
	srv.Register(messages.MethodNoiseGetAudioSeed, jsonrpc.NoParams(b.handleGetAudioSeed))
	srv.Register(messages.MethodNoiseGetWebGLSeed, jsonrpc.NoParams(b.handleGetWebGLSeed))
	srv.Register(messages.MethodNoiseGetFontSeed, jsonrpc.NoParams(b.handleGetFontSeed))
	srv.Register(messages.MethodStorageGetPolicy, jsonrpc.NoParams(b.handleGetStoragePolicy))
	srv.Register(messages.MethodPermissionsGetState, jsonrpc.WithParams[messages.PermissionQueryRequest](b.handleGetPermissionState))
	srv.Register(messages.MethodSessionGetInfo, jsonrpc.NoParams(b.handleGetSessionInfo))
	srv.Register(messages.MethodNetworkGetProfile, jsonrpc.NoParams(b.handleGetNetworkProfile))
	srv.Register(messages.MethodRendererEvent, jsonrpc.WithParams[messages.RendererEvent](b.handleRendererEvent))
}

// UpdateProfile hot-swaps the profile backing this bridge (used on rotation).
func (b *Bridge) UpdateProfile(p *identity.Profile) {
	b.profile.Store(p)
	b.log.Info("bridge profile updated", logging.FieldProfileID, p.ID)
}

// Profile returns the active snapshot. Callers must treat it as read-only.
func (b *Bridge) Profile() *identity.Profile { return b.profile.Load() }

// Keep the response and its log entry on the same profile during rotation.
func (b *Bridge) requestProfile(method string) *identity.Profile {
	p := b.Profile()
	b.log.Debug("bridge request",
		logging.FieldRPCMethod, method,
		logging.FieldSessionID, b.sessionID,
		logging.FieldProfileID, p.ID,
	)
	return p
}

// EncodeResult is a helper that marshals v and returns an error with context.
func EncodeResult(method string, v any) (json.RawMessage, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("bridge: encode result for %s: %w", method, err)
	}
	return data, nil
}
