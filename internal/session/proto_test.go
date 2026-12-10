package session

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHelloBuildVersionOptional(t *testing.T) {
	data, err := json.Marshal(Hello{Version: ProtocolVersion, PID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "buildVersion") {
		t.Errorf("empty BuildVersion should be omitted: %s", data)
	}

	var old Hello
	if err := json.Unmarshal([]byte(`{"version":1,"pid":2}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.BuildVersion != "" {
		t.Errorf("hello without buildVersion: %+v", old)
	}

	var current Hello
	if err := json.Unmarshal([]byte(`{"version":1,"pid":2,"buildVersion":"0.2.0"}`), &current); err != nil {
		t.Fatal(err)
	}
	if current.BuildVersion != "0.2.0" {
		t.Errorf("BuildVersion = %q", current.BuildVersion)
	}
}

// TestHelloDevOptional checks that a release server keeps saying nothing about
// Dev, and that a server from another build reads as unknown.
func TestHelloDevOptional(t *testing.T) {
	data, err := json.Marshal(Hello{Version: ProtocolVersion, PID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\"dev\"") {
		t.Errorf("a release server should omit dev: %s", data)
	}
	var old Hello
	if err := json.Unmarshal([]byte(`{"version":1,"pid":2}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.Dev {
		t.Errorf("hello without dev: %+v", old)
	}
	var dev Hello
	if err := json.Unmarshal([]byte(`{"version":1,"pid":2,"dev":true}`), &dev); err != nil {
		t.Fatal(err)
	}
	if !dev.Dev {
		t.Errorf("Dev = false, want true")
	}
}
