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
