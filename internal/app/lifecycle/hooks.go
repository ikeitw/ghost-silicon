// internal/app/lifecycle/hooks.go
// Package lifecycle — pre-built hook constructors for common subsystems.
// Each function returns a named Hook pair (start + stop) so the caller
// registers them consistently without duplicating the name strings.
package lifecycle

import "context"

// HookPair bundles a startup and shutdown hook under one name.
type HookPair struct {
	Name  string
	Start func(ctx context.Context) error
	Stop  func(ctx context.Context) error
}

// Register adds both hooks of a HookPair to the Manager.
func (m *Manager) Register(p HookPair) {
	m.OnStart(p.Name, p.Start)
	m.OnStop(p.Name, p.Stop)
}

// FuncHook creates a HookPair from plain functions.
func FuncHook(
	name string,
	start func(context.Context) error,
	stop func(context.Context) error,
) HookPair {
	return HookPair{Name: name, Start: start, Stop: stop}
}
