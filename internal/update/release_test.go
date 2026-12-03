package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCheckSelectsNewestCompatibleRelease(t *testing.T) {
	makeAsset := func(name string) asset {
		return asset{Name: name, Size: 1, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte{0}))}
	}
	releases := []release{
		{Tag: "v2.0.0-beta.10", Prerelease: true, Assets: []asset{makeAsset("gosthy-setup-2.0.0-arm64.exe")}},
		{Tag: "v9.0.0", Draft: true, Assets: []asset{makeAsset("gosthy-setup-9.0.0-arm64.exe")}},
		{
			Tag:    "v1.2.0",
			Assets: []asset{makeAsset("gosthy-setup-1.2.0-arm64.exe"), makeAsset("gosthy-setup-1.2.0-amd64.exe")},
		},
		{Tag: "v1.3.0", Assets: []asset{makeAsset("gosthy-setup-1.3.0-amd64.exe")}},
		{Tag: "v1.10.0", Assets: []asset{makeAsset("gosthy-setup-1.10.0-arm64.exe")}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Error("missing GitHub API media type")
		}
		if err := json.MarshalWrite(w, releases); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	for _, tc := range []struct{ current, version, name string }{
		{"1.1.0", "1.10.0", "gosthy-setup-1.10.0-arm64.exe"},
		{"1.10.0", "", ""},
		{"2.0.0-beta.9", "2.0.0-beta.10", "gosthy-setup-2.0.0-arm64.exe"},
	} {
		pkg, err := check(t.Context(), server.Client(), server.URL, "", tc.current, "windows", "arm64", "")
		if err != nil {
			t.Fatal(err)
		}
		if tc.version == "" {
			if pkg != nil {
				t.Errorf("check from %s returned %s", tc.current, pkg.Version)
			}
			continue
		}
		if pkg == nil || pkg.Version != tc.version || pkg.name != tc.name {
			t.Errorf("check from %s returned %+v", tc.current, pkg)
		}
	}
}

func TestPackageFormats(t *testing.T) {
	for _, tc := range []struct {
		name, goos, arch, format string
		want                     int
	}{
		{"gosthy-0.1.0.dmg", "darwin", "arm64", "", 1},
		{"gosthy-0.1.0-amd64.dmg", "darwin", "arm64", "", 0},
		{"gosthy_0.1.0_amd64.deb", "linux", "amd64", "deb", 2},
		{"gosthy-0.1.0-1.aarch64.rpm", "linux", "arm64", "rpm", 2},
		{"gosthy-0.1.0-1.x86_64.rpm", "linux", "amd64", "deb", 0},
		{"gosthy-0.1.0-linux-arm64.tar.gz", "linux", "arm64", "deb", 1},
	} {
		if got := packageRank(tc.name, tc.goos, tc.arch, tc.format); got != tc.want {
			t.Errorf("%s on %s/%s (%s): rank %d, want %d", tc.name, tc.goos, tc.arch, tc.format, got, tc.want)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDownloadedAndCleanDownloads(t *testing.T) {
	dir := t.TempDir()
	data := []byte("update")
	pkg := &Package{
		Version: "0.1.2",
		name:    "gosthy-0.1.2.dmg",
		size:    int64(len(data)),
		digest:  sha256.Sum256(data),
	}
	path := pkg.Path(dir)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if !pkg.Downloaded(dir) {
		t.Fatal("downloaded package not found")
	}
	pkg.digest[0] ^= 1
	if pkg.Downloaded(dir) {
		t.Fatal("a changed digest was accepted")
	}
	pkg.digest[0] ^= 1

	for _, version := range []string{"0.1.1", "0.1.2", "0.1.3"} {
		if err := os.MkdirAll(filepath.Join(dir, version), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	CleanDownloads(dir, "0.1.2")
	for _, tc := range []struct {
		version string
		exists  bool
	}{{"0.1.1", false}, {"0.1.2", false}, {"0.1.3", true}} {
		_, err := os.Stat(filepath.Join(dir, tc.version))
		if got := err == nil; got != tc.exists {
			t.Errorf("version %s exists=%v, want %v", tc.version, got, tc.exists)
		}
	}
}

func TestCheckFeedSelectsNewestCompatibleRelease(t *testing.T) {
	packageData := []byte("package")
	digest := sha256.Sum256(packageData)
	sums := func(names ...string) string {
		var b strings.Builder
		for _, name := range names {
			fmt.Fprintf(&b, "%x  %s\n", digest, name)
		}
		return b.String()
	}
	const feed = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry><link rel="alternate" href="https://github.com/johnny0x38e/gosthy/releases/tag/v2.0.0-beta.10"/></entry>
  <entry><link rel="alternate" href="https://github.com/johnny0x38e/gosthy/releases/tag/v1.10.0"/></entry>
  <entry><link rel="alternate" href="https://github.com/johnny0x38e/gosthy/releases/tag/v1.9.0"/></entry>
  <entry><link rel="alternate" href="https://github.com/johnny0x38e/gosthy/releases/tag/v1.3.0"/></entry>
  <entry><link rel="alternate" href="https://github.com/johnny0x38e/gosthy/releases/tag/v1.2.0"/></entry>
</feed>`
	var heads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases.atom":
			_, _ = io.WriteString(w, feed)
		case "/download/v1.10.0/SHA256SUMS":
			_, _ = io.WriteString(w, sums("gosthy-setup-1.10.0-arm64.exe"))
		case "/download/v1.9.0/SHA256SUMS":
			http.NotFound(w, r)
		case "/download/v1.3.0/SHA256SUMS":
			_, _ = io.WriteString(w, sums("gosthy-1.3.0.dmg", "gosthy-setup-1.3.0-arm64.exe"))
		case "/download/v2.0.0-beta.10/SHA256SUMS":
			_, _ = io.WriteString(w, sums("gosthy-2.0.0.dmg"))
		case "/download/v1.3.0/gosthy-1.3.0.dmg", "/download/v2.0.0-beta.10/gosthy-2.0.0.dmg":
			if r.Method != http.MethodHead {
				t.Errorf("%s: method %s, want HEAD", r.URL.Path, r.Method)
			}
			heads.Add(1)
			w.Header().Set("Content-Length", fmt.Sprint(len(packageData)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	for _, tc := range []struct {
		current, version, name string
	}{
		{"1.2.0", "1.3.0", "gosthy-1.3.0.dmg"},
		{"1.10.0", "", ""},
		{"2.0.0-beta.9", "2.0.0-beta.10", "gosthy-2.0.0.dmg"},
	} {
		pkg, err := checkFeed(
			t.Context(), server.Client(), server.URL+"/releases.atom", server.URL+"/download/",
			tc.current, "darwin", "arm64", "",
		)
		if err != nil {
			t.Fatal(err)
		}
		if tc.version == "" {
			if pkg != nil {
				t.Errorf("check from %s returned %s", tc.current, pkg.Version)
			}
			continue
		}
		if pkg == nil || pkg.Version != tc.version || pkg.name != tc.name || pkg.size != int64(len(packageData)) {
			t.Errorf("check from %s returned %+v", tc.current, pkg)
		}
	}
	if heads.Load() != 2 {
		t.Errorf("HEAD requests = %d, want 2", heads.Load())
	}
}

func TestReleaseTokenStaysOnGitHubAPI(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		response := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("package"))}
		if r.URL.Host == "api.github.com" {
			if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
				t.Errorf("API request sent Authorization %q", got)
			}
			response.StatusCode = http.StatusFound
			response.Header = http.Header{"Location": {"https://release-assets.githubusercontent.com/package"}}
		} else if r.Header.Get("Authorization") != "" {
			t.Error("GitHub token was forwarded to the download host")
		}
		return response, nil
	})}
	body, err := fetch(t.Context(), client, releasesAPI+"/assets/1", "application/octet-stream", "test-token")
	if err != nil {
		t.Fatal(err)
	}
	closeResponse(body)
}

func TestDownloadVerifiesAndReusesPackage(t *testing.T) {
	data := bytes.Repeat([]byte("package contents"), 1<<13)
	var served atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served.Add(1)
		_, _ = w.Write(data)
	}))
	defer server.Close()
	dir := t.TempDir()
	pkg := &Package{
		Version: "1.2.3",
		name:    "gosthy.dmg",
		url:     server.URL,
		size:    int64(len(data)),
		digest:  sha256.Sum256(data),
	}
	var progress []int
	path, err := pkg.download(
		t.Context(),
		server.Client(),
		server.URL,
		"",
		dir,
		func(p int) { progress = append(progress, p) },
	)
	if err != nil {
		t.Fatal(err)
	}
	if got, readErr := os.ReadFile(path); readErr != nil || !bytes.Equal(got, data) {
		t.Fatalf("invalid downloaded package at %s: %v", path, readErr)
	}
	if len(progress) == 0 || progress[len(progress)-1] != 99 || !slices.IsSorted(progress) {
		t.Errorf("invalid download progress: %v", progress)
	}
	if cached, downloadErr := pkg.download(
		t.Context(),
		server.Client(),
		server.URL,
		"",
		dir,
		nil,
	); downloadErr != nil || cached != path ||
		served.Load() != 1 {
		t.Fatalf("download was not reused: %q, %v, %d requests", cached, downloadErr, served.Load())
	}

	pkg.Version = "1.2.4"
	pkg.digest[0] ^= 1
	if rejected, downloadErr := pkg.download(
		t.Context(),
		server.Client(),
		server.URL,
		"",
		dir,
		nil,
	); downloadErr == nil ||
		rejected != "" {
		t.Fatalf("wrong digest accepted: %q, %v", rejected, downloadErr)
	}
	entries, err := os.ReadDir(filepath.Join(dir, pkg.Version))
	if err != nil || len(entries) != 0 {
		t.Errorf("rejected download left files: %v, %v", entries, err)
	}
}
