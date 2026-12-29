package validation

import (
	"testing"

	"ghost-silicon/internal/config/schema"
)

func TestIPCValidation(t *testing.T) {
	for _, name := range []string{"", "wrong", `\\.\pipe\`, `\\.\pipe\  `, `\\.\pipe\a/b`, `\\.\pipe\a\b`, `\\.\pipe\a` + "\n"} {
		var r Result
		validateIPC(&schema.IPCConfig{ReadTimeout: 1, WriteTimeout: 1, PipeName: name}, &r)
		if r.Valid() {
			t.Errorf("accepted %q", name)
		}
	}
	var r Result
	validateIPC(&schema.IPCConfig{ReadTimeout: 1, WriteTimeout: 1, PipeName: `\\.\pipe\ghost-silicon`}, &r)
	if !r.Valid() {
		t.Fatal(r.Error())
	}
}
