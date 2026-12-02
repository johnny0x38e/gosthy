package locales

import (
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"
)

func TestCatalogs(t *testing.T) {
	if got := Catalog.Languages(); !slices.Equal(got, []string{"en", "zh-Hans"}) {
		t.Fatalf("declared languages: %v", got)
	}
	read := func(path string) map[string]any {
		t.Helper()
		data, err := files.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var messages map[string]any
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Fatal(err)
		}
		return messages
	}
	en, zh := read("en.json"), read("zh-Hans.json")
	for key, value := range en {
		if _, isMessage := value.(string); !isMessage || strings.HasPrefix(key, "@") {
			continue
		}
		translation, ok := zh[key].(string)
		if !ok || translation == "" {
			t.Errorf("missing Chinese translation for %s", key)
		}
	}
	for key := range zh {
		if _, ok := en[key]; !ok && !strings.HasPrefix(key, "@") {
			t.Errorf("unknown Chinese message %s", key)
		}
	}
}

func TestFormattedMessages(t *testing.T) {
	if got := In("zh-Hans").ShowTab(3); got != "显示标签页 3" {
		t.Errorf("tab label = %q", got)
	}
	if got := In("en").ServerUptime(12345, "2m"); got != "pid 12345 · up 2m" {
		t.Errorf("server uptime = %q", got)
	}
}
