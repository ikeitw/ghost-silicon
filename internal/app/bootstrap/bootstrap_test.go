package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"ghost-silicon/internal/config/defaults"
)

func TestCloseReleasesTelemetryFiles(t *testing.T) {
	dir := t.TempDir()
	cfg := defaults.Config()
	cfg.Telemetry.LogFile = filepath.Join(dir, "app.log")
	cfg.Telemetry.AuditFile = filepath.Join(dir, "audit.log")
	app, err := Run(Options{OverrideConfig: cfg})
	if err != nil {
		t.Fatal(err)
	}
	LogAuditEvent(app.Auditor, cfg)
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{cfg.Telemetry.LogFile, cfg.Telemetry.AuditFile} {
		// Windows refuses to delete either file while its handle is open.
		if err := os.Remove(path); err != nil {
			t.Error(err)
		}
	}
}
