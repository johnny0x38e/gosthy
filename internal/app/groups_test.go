package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
)

func TestFolderGroupsAndDisambiguation(t *testing.T) {
	messages := locales.In("en")
	t1 := tabOf(10, "a1", paneWith(1, "zsh", "/tmp/work/api", true))
	t2 := tabOf(20, "web", paneWith(2, "node", "/tmp/work/web", false))
	t3 := tabOf(30, "a2", paneWith(3, "go", "/tmp/work/api", false))
	t4 := tabOf(40, "p-api", paneWith(4, "zsh", "/tmp/personal/api", true))
	t5 := tabOf(50, "nodir", paneWith(5, "zsh", "", true))

	a := &App{tabs: []*Tab{t1, t2, t3, t4, t5}, active: 2}
	groups := a.folderGroups(messages)
	if len(groups) != 4 {
		t.Fatalf("got %d groups, want 4: %+v", len(groups), groups)
	}
	if len(groups[0].Tabs) != 2 || groups[0].Tabs[0].Tab != t1 || groups[0].Tabs[1].Tab != t3 {
		t.Fatalf("first group tabs = %+v, want [t1, t3]", groups[0].Tabs)
	}
	if !groups[0].HasActive {
		t.Errorf("first group should have active tab")
	}
	if groups[1].Label != "web" {
		t.Errorf("second group label = %q, want web", groups[1].Label)
	}
	// Colliding "api" basenames must be disambiguated.
	if groups[0].Label == groups[2].Label {
		t.Errorf("colliding folder labels were not disambiguated: %q vs %q", groups[0].Label, groups[2].Label)
	}
	if groups[0].Label != shortDir(filepath.Clean("/tmp/work/api")) {
		t.Errorf("disambiguated label = %q", groups[0].Label)
	}
	if groups[3].Label != "Other" {
		t.Errorf("empty dir label = %q, want Other", groups[3].Label)
	}
}

func TestSidebarFolderGroupsUI(t *testing.T) {
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs = config.Settings{
		FontSize:          config.DefaultFontSize,
		TabBarPosition:    config.TabBarLeft,
		GroupTabsByFolder: true,
	}

	t1 := tabOf(10, "api-shell", paneWith(1, "zsh", "/tmp/proj-api", true))
	t2 := tabOf(20, "web-dev", paneWith(2, "node", "/tmp/proj-web", false))
	t3 := tabOf(30, "api-test", paneWith(3, "go", "/tmp/proj-api", false))
	a := &App{tabs: []*Tab{t1, t2, t3}, active: 0}

	tt := ui.NewTester(a.view, 900, 640)
	tt.Frame()

	for _, want := range []string{"proj-api", "proj-web", "api-shell", "api-test", "web-dev"} {
		if !tt.HasText(want) {
			t.Errorf("grouped sidebar missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Collapsing proj-api hides its child sessions.
	if err := tt.Click("proj-api"); err != nil {
		t.Fatalf("collapse proj-api: %v", err)
	}
	tt.Frame()
	if tt.HasText("api-shell") || tt.HasText("api-test") {
		t.Fatalf("collapsed folder still shows child sessions; texts=%q", tt.Texts())
	}
	if !tt.HasText("web-dev") {
		t.Fatalf("other folder should remain expanded; texts=%q", tt.Texts())
	}

	// Clicking proj-api again expands it.
	if err := tt.Click("proj-api"); err != nil {
		t.Fatalf("expand proj-api: %v", err)
	}
	tt.Frame()
	if !tt.HasText("api-shell") || !tt.HasText("api-test") {
		t.Fatalf("re-expanded folder missing child sessions; texts=%q", tt.Texts())
	}
}

func TestHorizontalTabBarFolderGroupsUI(t *testing.T) {
	for _, pos := range []string{config.TabBarTop, config.TabBarBottom} {
		t.Run(pos, func(t *testing.T) {
			old := config.Prefs
			t.Cleanup(func() { config.Prefs = old })
			config.Prefs = config.Settings{
				FontSize:          config.DefaultFontSize,
				TabBarPosition:    pos,
				GroupTabsByFolder: true,
			}

			t1 := tabOf(10, "api-1", paneWith(1, "zsh", "/tmp/proj-api", true))
			t2 := tabOf(20, "web-1", paneWith(2, "node", "/tmp/proj-web", false))
			t3 := tabOf(30, "cli-1", paneWith(3, "go", "/tmp/proj-cli", false))
			a := &App{tabs: []*Tab{t1, t2, t3}, active: 0}

			tt := ui.NewTester(a.view, 1000, 640)
			tt.Frame()

			if !tt.HasText("proj-api") || !tt.HasText("proj-web") || !tt.HasText("proj-cli") {
				t.Fatalf("horizontal grouped tabs missing folder chips; texts=%q", tt.Texts())
			}

			for _, name := range []string{"proj-api", "proj-web", "proj-cli"} {
				if err := tt.Click(name); err != nil {
					t.Fatalf("click %s chip: %v", name, err)
				}
				tt.Frame()
			}
			for _, dir := range []string{"/tmp/proj-api", "/tmp/proj-web", "/tmp/proj-cli"} {
				if !a.folderFolded[folderGroupKey(dir)] {
					t.Fatalf("expected %s folder collapsed", dir)
				}
			}

			track, ok := tt.AccessByRole(ui.RoleTabList, "Tabs")
			if !ok {
				t.Fatal("missing tab track")
			}
			first, ok := tt.AccessByRole(ui.RoleButton, "proj-api")
			if !ok {
				t.Fatal("missing first folder chip")
			}
			last, ok := tt.AccessByRole(ui.RoleButton, "proj-cli")
			if !ok {
				t.Fatal("missing last folder chip")
			}
			left := first.Bounds.X - track.Bounds.X
			right := track.Bounds.X + track.Bounds.W - (last.Bounds.X + last.Bounds.W)
			if left < 3 || right < 3 {
				t.Errorf("chip inset too small: left=%v right=%v first=%+v last=%+v track=%+v",
					left, right, first.Bounds, last.Bounds, track.Bounds)
			}
			if abs(left-right) > 0.5 {
				t.Errorf("chip outer spacing differs: left=%v right=%v first=%+v last=%+v track=%+v",
					left, right, first.Bounds, last.Bounds, track.Bounds)
			}
		})
	}
}
