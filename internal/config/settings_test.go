package config

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/johnny0x38e/gosthy/internal/session"
)

func TestNormalizeTabBarAndPaneStyle(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"left", TabBarLeft},
		{"Right", TabBarRight},
		{" TOP ", TabBarTop},
		{"bottom", TabBarBottom},
		{"above", ""},
		{"nope", ""},
	}
	for _, c := range cases {
		if got := NormalizeTabBar(c.in); got != c.want {
			t.Errorf("NormalizeTabBar(%q)=%q, want %q", c.in, got, c.want)
		}
	}
	if NormalizePaneStyle("") != "" || NormalizePaneStyle("COMPACT") != PaneCompact {
		t.Errorf("pane style empty=%q compact=%q", NormalizePaneStyle(""), NormalizePaneStyle("COMPACT"))
	}
	if NormalizePaneStyle("cozy") != "" {
		t.Errorf("invalid pane style %q", NormalizePaneStyle("cozy"))
	}
	s := Settings{}
	if s.TabBar() != TabBarLeft || s.Density() != PaneComfortable || !s.VerticalTabs() {
		t.Fatalf("defaults tab=%q density=%q vertical=%v", s.TabBar(), s.Density(), s.VerticalTabs())
	}
	s.TabBarPosition, s.PaneStyle = TabBarTop, PaneCompact
	if s.TabBar() != TabBarTop || s.Density() != PaneCompact || s.VerticalTabs() {
		t.Fatalf("top/compact tab=%q density=%q vertical=%v", s.TabBar(), s.Density(), s.VerticalTabs())
	}
}

func TestSettingsJSONRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)
	old := Prefs
	t.Cleanup(func() { Prefs = old })

	var invalid Settings
	if err := json.Unmarshal([]byte(`{"tabBarPosition":"sideways","paneStyle":"huge"}`), &invalid); err != nil {
		t.Fatal(err)
	}
	invalid.TabBarPosition = NormalizeTabBar(invalid.TabBarPosition)
	invalid.PaneStyle = NormalizePaneStyle(invalid.PaneStyle)
	if invalid.TabBarPosition != "" || invalid.PaneStyle != "" {
		t.Fatalf("invalid not cleared: %+v", invalid)
	}
	if invalid.TabBar() != TabBarLeft || invalid.Density() != PaneComfortable {
		t.Fatalf("fallback tab=%q density=%q", invalid.TabBar(), invalid.Density())
	}

	var ok Settings
	if err := json.Unmarshal([]byte(`{"tabBarPosition":"BOTTOM","paneStyle":"Compact"}`), &ok); err != nil {
		t.Fatal(err)
	}
	ok.TabBarPosition = NormalizeTabBar(ok.TabBarPosition)
	ok.PaneStyle = NormalizePaneStyle(ok.PaneStyle)
	if ok.TabBar() != TabBarBottom || ok.Density() != PaneCompact {
		t.Fatalf("valid tab=%q density=%q", ok.TabBar(), ok.Density())
	}

	if err := os.MkdirAll(session.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	Prefs = Settings{
		TabBarPosition: TabBarRight,
		PaneStyle:      PaneComfortable,
		FontSize:       DefaultFontSize,
		LineHeight:     DefaultLineHeight,
	}
	Save()
	b, err := os.ReadFile(Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved Settings
	if json.Unmarshal(b, &saved) != nil || saved.TabBarPosition != TabBarRight || saved.PaneStyle != PaneComfortable {
		t.Fatalf("saved %s", b)
	}
	if saved.FontSize != 13 || saved.LineHeight != 1 {
		t.Fatalf("saved typography font=%v line=%v, want 13 / 1", saved.FontSize, saved.LineHeight)
	}
}

func TestDefaultTypography(t *testing.T) {
	if DefaultFontSize != 13 {
		t.Fatalf("DefaultFontSize=%v, want 13", DefaultFontSize)
	}
	if DefaultLineHeight != 1 {
		t.Fatalf("DefaultLineHeight=%v, want 1", DefaultLineHeight)
	}
	var zero Settings
	zero.applyTypographyDefaults()
	if zero.FontSize != 13 || zero.LineHeight != 1 {
		t.Fatalf("empty settings font=%v line=%v, want 13 / 1", zero.FontSize, zero.LineHeight)
	}
	ok := Settings{FontSize: 16, LineHeight: 1.2}
	ok.applyTypographyDefaults()
	if ok.FontSize != 16 || ok.LineHeight != 1.2 {
		t.Fatalf("kept custom typography font=%v line=%v", ok.FontSize, ok.LineHeight)
	}
	bad := Settings{FontSize: 2, LineHeight: -1}
	bad.applyTypographyDefaults()
	if bad.FontSize != 13 || bad.LineHeight != 1 {
		t.Fatalf("invalid typography font=%v line=%v, want 13 / 1", bad.FontSize, bad.LineHeight)
	}
}
