// Command ghost-silicon runs the Windows browser or the headless bridge.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"ghost-silicon/internal/app/bootstrap"
	"ghost-silicon/internal/app/lifecycle"
	"ghost-silicon/internal/app/shutdown"
	"ghost-silicon/pkg/bridge"
	"ghost-silicon/pkg/version"
)

//go:generate windres -i resource.rc -o resource.syso -O coff

func main() {
	if err := run(); err != nil {
		showFatalError(err)
		os.Exit(1)
	}
}

func run() error {
	var (
		configPath  = flag.String("config", "", "path to ghost-silicon.yaml (auto-discovered if empty)")
		showVersion = flag.Bool("version", false, "print version and exit")
		headless    = flag.Bool("headless", false, "supervisor-only mode, no GUI")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println(version.FullString())
		return nil
	}

	resolvedConfig := *configPath
	if resolvedConfig == "" {
		resolvedConfig = discoverConfig()
	}

	app, err := bootstrap.Run(bootstrap.Options{
		ConfigPath: resolvedConfig,
	})
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	defer app.Close()

	cfg := app.Config
	log := app.Log

	s, err := prepareSession(app, *headless)
	if err != nil || s == nil {
		return err
	}

	br := bridge.New(s.profile, s.id, log, app.Auditor)
	lc := lifecycle.NewManager(log)
	if err := registerIPC(app, lc, br); err != nil {
		return err
	}
	registerRenderer(app, lc, s)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := lc.Start(ctx); err != nil {
		return fmt.Errorf("startup: %w", err)
	}

	log.Info("ghost-silicon running",
		"session_id", s.id,
		"pipe", cfg.IPC.PipeName,
		"version", version.Version,
		"headless", *headless,
		"config", resolvedConfig,
	)

	stop := func() {
		cancel()
		shutCtx, shutCancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
		defer shutCancel()
		_ = lc.Stop(shutCtx)
	}
	if *headless {
		done := make(chan struct{})
		go func() {
			defer close(done)
			<-ctx.Done()
			stop()
		}()
		shutdown.NewHandler(cfg.App.ShutdownTimeout, log).WaitForSignal(cancel, done)
		return nil
	}
	defer stop()
	return runDesktop(app, s, br, cancel)
}

// discoverConfig searches well-known locations for ghost-silicon.yaml so the
// binary works when double-clicked without any CLI arguments.
func discoverConfig() string {
	exePath, err := os.Executable()
	if err != nil {
		return ""
	}
	exeDir := filepath.Dir(exePath)

	candidates := []string{
		filepath.Join(exeDir, "configs", "ghost-silicon.yaml"),                     // next to exe
		filepath.Join(exeDir, "..", "configs", "ghost-silicon.yaml"),               // dev layout
		filepath.Join(os.Getenv("APPDATA"), "ghost-silicon", "ghost-silicon.yaml"), // installed
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "" // loader falls back to built-in defaults
}
