package bridge

import (
	"context"
	"testing"

	"ghost-silicon/internal/ipc/messages"
	"ghost-silicon/internal/telemetry/logging"
	"ghost-silicon/pkg/identity"
)

func TestProfileSwapDuringRequests(t *testing.T) {
	log, err := logging.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	first, second := &identity.Profile{}, &identity.Profile{}
	first.Hardware.GPUVendor, first.Hardware.GPURenderer = "a", "a"
	second.Hardware.GPUVendor, second.Hardware.GPURenderer = "b", "b"
	b := New(first, "test", log, nil)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 32; i++ {
			b.UpdateProfile(second)
			b.UpdateProfile(first)
		}
	}()
	for i := 0; i < 512; i++ {
		v, err := b.handleGetGPU(context.Background())
		if err != nil {
			t.Error(err)
			break
		}
		gpu := v.(*messages.HardwareGPUResponse)
		if gpu.Vendor != gpu.Renderer {
			t.Errorf("mixed profiles: %+v", gpu)
			break
		}
	}
	<-done
	if b.Profile() != first {
		t.Error("wrong final profile")
	}
}
