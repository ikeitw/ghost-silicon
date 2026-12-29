package main

import (
	"context"
	"fmt"
	"net"

	"ghost-silicon/internal/app/bootstrap"
	"ghost-silicon/internal/app/lifecycle"
	"ghost-silicon/internal/engine/adapter"
	eruntime "ghost-silicon/internal/engine/runtime"
	"ghost-silicon/internal/ipc/jsonrpc"
	"ghost-silicon/internal/ipc/namedpipe"
	"ghost-silicon/internal/platform/windows/process"
	"ghost-silicon/pkg/bridge"
	"ghost-silicon/pkg/renderer"
)

// The named pipe is shared by desktop and headless modes.
func registerIPC(app *bootstrap.App, lc *lifecycle.Manager, br *bridge.Bridge) error {
	cfg, log := app.Config, app.Log
	rpcSrv := jsonrpc.NewServer(log)
	br.Register(rpcSrv)

	pipeListener := namedpipe.NewListener(cfg.IPC.PipeName, log)
	if err := pipeListener.Listen(); err != nil {
		return fmt.Errorf("pipe listener: %w", err)
	}

	lc.OnStart("ipc-bridge", func(ctx context.Context) error {
		go func() {
			err := pipeListener.Serve(ctx, func(conn net.Conn) {
				rpcSrv.ServeConn(ctx, conn)
			})
			if err != nil {
				log.Error("pipe listener stopped", "error", err.Error())
			}
		}()
		return nil
	})
	lc.OnStop("ipc-bridge", func(_ context.Context) error {
		return pipeListener.Close()
	})

	return nil
}

// An explicit executable currently enables the mock adapter. Embedded
// WebView2 is owned by the window and has no separate lifecycle hook.
func registerRenderer(app *bootstrap.App, lc *lifecycle.Manager, s *session) {
	cfg, log := app.Config, app.Log
	if cfg.Engine.Executable == "" {
		log.Info("renderer: using embedded WebView2 — no separate process")
		return
	}
	eng, err := adapter.Global.Get("mock", cfg.Engine.Executable)
	if err != nil {
		log.Warn("renderer adapter not found — using mock", "engine", cfg.Engine.Executable)
		eng = adapter.NewMockAdapter()
	}

	rt := eruntime.New(eruntime.Options{
		Adapter: eng,
		Log:     log,
		Auditor: app.Auditor,
		RestartPolicy: process.RestartPolicy{
			MaxCrashes:   cfg.Engine.CrashRestartLimit,
			InitialDelay: cfg.Engine.CrashRestartDelay,
			MaxDelay:     cfg.Engine.CrashRestartDelay * 10,
		},
	})

	startOpts := renderer.StartOptions{
		ProfileID:   s.profile.ID,
		SessionID:   s.id,
		PipeName:    cfg.IPC.PipeName,
		UserDataDir: s.layout.Root,
		CacheDir:    s.layout.Cache,
		ExtraArgs:   cfg.Engine.Args,
	}

	lc.OnStart("renderer", func(ctx context.Context) error {
		go func() {
			if err := rt.Start(ctx, startOpts); err != nil {
				log.Error("renderer exited", "error", err.Error())
			}
		}()
		return nil
	})
	lc.OnStop("renderer", func(_ context.Context) error {
		return rt.Stop(cfg.App.ShutdownTimeout)
	})
}
