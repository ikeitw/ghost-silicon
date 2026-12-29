// Package envblock constructs renderer environments without changing the host.
package envblock

import (
	"os"
	"runtime"
	"sort"
	"strings"
)

// Builder stores the latest spelling and value for each environment key.
type Builder struct{ entries map[string]string }

func key(name string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(name)
	}
	return name
}

func New() *Builder {
	b := &Builder{entries: make(map[string]string)}
	for _, entry := range os.Environ() {
		// Windows can supply drive-specific entries such as =C:=C:\work.
		if len(entry) < 2 {
			continue
		}
		if i := strings.IndexByte(entry[1:], '='); i >= 0 {
			b.entries[key(entry[:i+1])] = entry
		}
	}
	return b
}

func (b *Builder) Set(name, value string) *Builder {
	b.entries[key(name)] = name + "=" + value
	return b
}

func (b *Builder) Remove(names ...string) *Builder {
	for _, name := range names {
		delete(b.entries, key(name))
	}
	return b
}

func (b *Builder) SetSession(sessionID, profileID, pipeName string) *Builder {
	return b.Set("GS_SESSION_ID", sessionID).Set("GS_PROFILE_ID", profileID).Set("GS_PIPE_NAME", pipeName)
}

// SetProfileEnv preserves the original Windows argument order.
func (b *Builder) SetProfileEnv(profileID, sessionID, pipeName string) *Builder {
	return b.SetSession(sessionID, profileID, pipeName)
}

func (b *Builder) Build() []string {
	out := make([]string, 0, len(b.entries))
	for _, entry := range b.entries {
		out = append(out, entry)
	}
	sort.Strings(out)
	return out
}
