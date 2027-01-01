package main

import (
	"encoding/json"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
)

func sample(data source) sdk.Input {
	raw, _ := json.Marshal(data)
	values := map[string]json.RawMessage{}
	for k := range checks {
		values[k] = raw
	}
	values["graphics.vulkan"] = json.RawMessage(`{"devices":["GPU"]}`)
	return sdk.Input{Facts: values}
}

func TestCatalog(t *testing.T) {
	for key := range checks {
		t.Run(key, func(t *testing.T) {
			c := module(key, true)
			if c.Translations["en"]["name"] == "" || len(c.Profiles) != 1 || len(c.Requires) == 0 {
				t.Fatal(c.Manifest())
			}
			if s := c.Run(sdk.Input{}).Status; s != "UNKNOWN" {
				t.Fatal(s)
			}
			if s := module(key, false).Run(sdk.Input{}).Status; s != "SKIP" {
				t.Fatal(s)
			}
			d := source{Present: map[string]bool{"git": true, "git-lfs": true, "vulkan.32": true, "vulkan.64": true, "ollama.active": true}, Values: map[string]int64{"total.bytes": 10}}
			if result := c.Run(sample(d)); result.Status != "INFO" && result.Status != "PASS" {
				t.Fatal(result)
			}
			d.Present = map[string]bool{}
			d.Values["total.bytes"] = -1
			if result := c.Run(sample(d)); result.Status != "UNKNOWN" && result.Status != "WARN" {
				t.Fatal(result)
			}
		})
	}
}

func TestDriver(t *testing.T) {
	for _, test := range []struct {
		cuda, driver int64
		status       string
	}{{11, 440, "WARN"}, {12, 525, "INFO"}, {13, 575, "WARN"}, {13, 580, "INFO"}, {14, 700, "UNKNOWN"}} {
		data := source{Present: map[string]bool{}, Values: map[string]int64{"nvidia.driver": test.driver, "cuda.major": test.cuda}}
		if result := module("ai.compute", true).Run(sample(data)); result.Status != test.status {
			t.Fatal(test, result)
		}
	}
}
