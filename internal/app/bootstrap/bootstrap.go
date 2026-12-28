// internal/app/bootstrap/bootstrap.go
// Package bootstrap wires every subsystem together and hands a fully
// initialised App to the caller.  It is the only place that knows about
// all packages at once.
package bootstrap

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"ghost-silicon/internal/config/loader"
	"ghost-silicon/internal/config/schema"
	"ghost-silicon/internal/config/validation"
	"ghost-silicon/internal/telemetry/audit"
	"ghost-silicon/internal/telemetry/logging"
)

// App is the fully wired application ready to run.
type App struct {
	Config  *schema.Config
	Log     *logging.Logger
	Auditor *audit.Logger
	owned   []io.Closer
}

// Close releases only the telemetry files opened by Run.
func (a *App) Close() error {
	var err error
	for _, closer := range a.owned {
		err = errors.Join(err, closer.Close())
	}
	a.owned = nil
	return err
}

// Run loads configuration, validates it, wires telemetry, and returns an App.
func Run(opts Options) (*App, error) {
	// ── 1. Load configuration ────────────────────────────────────────────
	var cfg *schema.Config
	var err error

	if opts.OverrideConfig != nil {
		cfg = opts.OverrideConfig
	} else {
		paths := []string{opts.ConfigPath}
		paths = append(paths, opts.ExtraConfigs...)
		cfg, err = loader.LoadMultiple(paths...)
		if err != nil {
			return nil, fmt.Errorf("bootstrap: load config: %w", err)
		}
	}

	// ── 1b. Resolve DataDir before validation ───────────────────────────
	// The YAML config may set data_dir: "" (or omit it) to mean "use the
	// platform default".  We must expand it here — before step 2 — because
	// validation rejects an empty DataDir and step 4 (path resolution for
	// ProfileDir / BaseDir) depends on DataDir being set first.
	if cfg.App.DataDir == "" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			cfg.App.DataDir = filepath.Join(appData, "ghost-silicon")
		} else {
			home, _ := os.UserHomeDir()
			cfg.App.DataDir = filepath.Join(home, ".ghost-silicon")
		}
	}

	// ── 2. Validate configuration ────────────────────────────────────────
	result := validation.Validate(cfg)
	if !result.Valid() {
		return nil, fmt.Errorf("bootstrap: invalid config:\n%s", result.Error())
	}

	// ── 3. Wire telemetry ────────────────────────────────────────────────
	app := &App{Config: cfg}
	log := opts.Log
	if log == nil {
		log, err = logging.New(&logging.Options{
			Level:      cfg.Telemetry.Level,
			Format:     cfg.Telemetry.Format,
			OutputFile: cfg.Telemetry.LogFile,
		})
		if err != nil {
			return nil, fmt.Errorf("bootstrap: init logger: %w", err)
		}
		app.owned = append(app.owned, log)
	}

	auditor := opts.Auditor
	if auditor == nil {
		if cfg.Telemetry.AuditFile != "" {
			a, closer, err := audit.NewLoggerFromPath(cfg.Telemetry.AuditFile)
			if err != nil {
				_ = app.Close()
				return nil, fmt.Errorf("bootstrap: init audit logger: %w", err)
			}
			app.owned = append(app.owned, closer)
			auditor = a
		} else {
			auditor = audit.New(os.Stderr)
		}
	}

	// ── 4. Resolve late-bound config paths ───────────────────────────────
	if cfg.Identity.ProfileDir == "" {
		cfg.Identity.ProfileDir = filepath.Join(cfg.App.DataDir, "profiles")
	}
	if cfg.Storage.BaseDir == "" {
		cfg.Storage.BaseDir = filepath.Join(cfg.App.DataDir, "sessions")
	}

	log.Info("ghost-silicon starting",
		"data_dir", cfg.App.DataDir,
		"engine", cfg.Engine.Executable,
		"pipe", cfg.IPC.PipeName,
	)

	app.Log = log
	app.Auditor = auditor
	return app, nil
}
