package main

import (
	"encoding/json"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
)

func TestReserve(t *testing.T) {
	for _, tc := range []struct {
		disk, mem uint64
		status    string
	}{
		{20 * gib, 4 * gib, "PASS"},
		{20*gib - 1, 4 * gib, "WARN"},
		{21 * gib, 4*gib - 1, "WARN"},
		{101 * gib, 4 * gib, "UNKNOWN"},
	} {
		disk, _ := json.Marshal(sdk.Capacity{Total: 100 * gib, Available: tc.disk})
		mem, _ := json.Marshal(sdk.Capacity{Total: 8 * gib, Available: tc.mem})
		in := sdk.Input{Facts: map[string]json.RawMessage{"storage.space": disk, "system.memory": mem}}
		if got := check(in); got.Status != tc.status {
			t.Errorf("%+v → %+v", tc, got)
		}
	}
	if got := check(sdk.Input{}); got.Status != "UNKNOWN" {
		t.Fatal(got)
	}
}
