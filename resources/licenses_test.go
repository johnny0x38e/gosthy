package resources

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Bundled copies of license texts. Keep them identical to the sources:
//
//	THIRD_PARTY_NOTICES.md  <- repo root
//	OFL.txt                 <- assets/fonts/OFL.txt
//	LUCIDE-LICENSE.txt      <- assets/icons/LICENSE
func TestLicensesMatchSources(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	pairs := [][2]string{
		{"THIRD_PARTY_NOTICES.md", filepath.Join("resources", "licenses", "THIRD_PARTY_NOTICES.md")},
		{filepath.Join("assets", "fonts", "OFL.txt"), filepath.Join("resources", "licenses", "OFL.txt")},
		{filepath.Join("assets", "icons", "LICENSE"), filepath.Join("resources", "licenses", "LUCIDE-LICENSE.txt")},
	}
	for _, p := range pairs {
		want, err := os.ReadFile(filepath.Join(root, p[0]))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(root, p[1]))
		if err != nil {
			t.Fatalf("%s: %v (copy the source into resources/licenses/)", p[1], err)
		}
		if !bytes.Equal(want, got) {
			t.Errorf("%s is stale; copy %s into it", p[1], p[0])
		}
	}
}

func findRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for d := wd; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "mygo.json")); err == nil {
			return d, nil
		}
		if d == filepath.Dir(d) {
			return "", os.ErrNotExist
		}
	}
}
