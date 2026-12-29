package browser

import (
	"testing"
	"time"

	"ghost-silicon/pkg/identity"
)

func TestDiscardStaleRotation(t *testing.T) {
	policy := identity.RotationPolicy{Trigger: identity.RotationOnInterval, Interval: time.Hour}
	prof := identity.Windows11DesktopTemplate()
	old, err := identity.NewRotationState(prof, policy)
	if err != nil {
		t.Fatal(err)
	}
	current, err := identity.NewRotationState(prof, policy)
	if err != nil {
		t.Fatal(err)
	}
	p := &WebViewPanel{rotPolicy: policy, rotState: current}
	// These callbacks must return before accessing any UI or bridge resources.
	p.applyRotation(old, prof, "interval")
	p.applyRotation(current, &identity.Profile{}, "request-count")
	p.scheduleRotation()
	if p.rotationTimer == nil {
		t.Fatal("missing interval timer")
	}
	p.shutdownTabs()
	if p.rotationTimer.Stop() {
		t.Fatal("timer still running after shutdown")
	}
	p.applyRotation(current, prof, "interval")
}
