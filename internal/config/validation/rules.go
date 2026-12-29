package validation

import (
	"fmt"
	"strings"
	"unicode"
)

// IsSafePipeName returns an error if name is not a valid Windows named pipe path.
// Valid form: \\.\pipe\<name> where <name> contains only safe characters.
func IsSafePipeName(name string) error {
	const prefix = `\\.\pipe\`
	if !strings.HasPrefix(name, prefix) {
		return fmt.Errorf("pipe name must start with %q", prefix)
	}
	suffix := name[len(prefix):]
	if strings.TrimSpace(suffix) == "" {
		return fmt.Errorf("pipe name suffix must not be empty")
	}
	for _, r := range suffix {
		if unicode.IsControl(r) || r == '\\' || r == '/' {
			return fmt.Errorf("pipe name suffix contains invalid character %q", r)
		}
	}
	return nil
}
