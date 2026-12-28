package protocol

import (
	"encoding/json"
	"testing"
)

func TestRequestIDRoundTrip(t *testing.T) {
	var id RequestID
	for _, tt := range []struct{ wire, display string }{
		{`"request"`, "request"},
		{"65", "65"},
		{"-1", "-1"},
		{`"0007"`, "0007"},
		{"0", "0"},
	} {
		if err := json.Unmarshal([]byte(tt.wire), &id); err != nil {
			t.Fatal(err)
		}
		if id.String() != tt.display {
			t.Errorf("displayed %s as %q", tt.wire, id.String())
		}
		wire, err := json.Marshal(&id)
		if err != nil || string(wire) != tt.wire {
			t.Errorf("round trip %s produced %s, err %v", tt.wire, wire, err)
		}
	}
}
