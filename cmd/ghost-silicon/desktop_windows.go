package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"

	"ghost-silicon/internal/app/bootstrap"
	"ghost-silicon/pkg/bridge"
	"ghost-silicon/pkg/browser"
)

// showFatalError shows a Windows MessageBox with the error message (visible
// when double-clicking with no console) and writes a crash.log to APPDATA.
func showFatalError(err error) {
	msg := fmt.Sprintf(
		"Ghost-Silicon failed to start:\n\n%v\n\nA crash log has been written to:\n%%APPDATA%%\\ghost-silicon\\crash.log",
		err,
	)

	if appData := os.Getenv("APPDATA"); appData != "" {
		logDir := filepath.Join(appData, "ghost-silicon")
		_ = os.MkdirAll(logDir, 0o700)
		_ = os.WriteFile(filepath.Join(logDir, "crash.log"), []byte(msg+"\n"), 0o600)
	}

	title, _ := windows.UTF16PtrFromString("Ghost-Silicon — Startup Error")
	text, _ := windows.UTF16PtrFromString(msg)
	_, _ = windows.MessageBox(0, text, title, windows.MB_ICONERROR|windows.MB_OK)
}

func runDesktop(app *bootstrap.App, s *session, br *bridge.Bridge, cancel context.CancelFunc) error {
	cfg, log := app.Config, app.Log
	rotPolicy := rotationPolicy(cfg.Identity.Rotation)
	win, err := browser.NewWindow(browser.WindowOptions{
		Bridge:          br,
		UserDataDir:     s.userDataDir,
		PipeName:        cfg.IPC.PipeName,
		SearchEngineURL: s.searchEngineURL,
		Log:             log,
		IdentityStore:   s.store,
		RotationPolicy:  rotPolicy,
	})
	if err != nil {
		return fmt.Errorf("browser window create: %w", err)
	}

	winDone := make(chan struct{})
	defer close(winDone)
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		defer signal.Stop(sigCh)
		select {
		case sig := <-sigCh:
			log.Info("signal received — closing window", "signal", sig.String())
			win.Close()
			cancel()
		case <-winDone:
		}
	}()

	if err := win.Open(); err != nil {
		return fmt.Errorf("browser window: %w", err)
	}
	return nil
}
