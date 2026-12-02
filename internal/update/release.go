package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

// TokenEnv names the optional token for reading a private release repository.
const TokenEnv = "GOSTHY_UPDATE_TOKEN"

const (
	releasesAPI = "https://api.github.com/repos/johnny0x38e/gosthy/releases"
	packagesURL = "https://github.com/johnny0x38e/gosthy/releases/download/"
)

// ErrReleaseAccess indicates that GitHub denied access to the release feed.
var ErrReleaseAccess = errors.New("GitHub release access required")

var httpClient = &http.Client{Timeout: 10 * time.Minute}

// Client reads releases and downloads their packages from GitHub.
type Client struct{ token string }

func NewClient(token string) Client { return Client{token: strings.TrimSpace(token)} }

// Package is an installer or archive from a Gosthy release.
type Package struct {
	Version string
	name    string
	url     string
	assetID int64
	size    int64
	digest  [sha256.Size]byte
}

// Path returns where Download keeps this package under dir.
func (p *Package) Path(dir string) string {
	return filepath.Join(dir, p.Version, p.name)
}

// Downloaded reports whether dir already holds this exact package.
func (p *Package) Downloaded(dir string) bool {
	data, err := os.ReadFile(p.Path(dir))
	if err != nil || int64(len(data)) != p.size {
		return false
	}
	sum := sha256.Sum256(data)
	return bytes.Equal(sum[:], p.digest[:])
}

// CleanDownloads removes packages for current or older versions from dir.
// Packages for versions newer than current stay for a later install.
func CleanDownloads(dir, current string) {
	currentTag := versionTag(current)
	if !semver.IsValid(currentTag) {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		tag := versionTag(entry.Name())
		if semver.IsValid(tag) && semver.Compare(tag, currentTag) <= 0 {
			if err := os.RemoveAll(filepath.Join(dir, entry.Name())); err != nil {
				log.Printf("cleaning update download: %v", err)
			}
		}
	}
}

type release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

type asset struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
}

// HasVersion reports whether the build has a version suitable for update checks.
func HasVersion(version string) bool { return semver.IsValid(versionTag(version)) }

func versionTag(version string) string { return "v" + strings.TrimPrefix(version, "v") }

// Check finds the newest applicable package newer than the running version.
func (c Client) Check(ctx context.Context, version string) (*Package, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return check(
		ctx,
		httpClient,
		releasesAPI+"?per_page=100",
		c.token,
		version,
		runtime.GOOS,
		runtime.GOARCH,
		linuxPackage(),
	)
}

func check(
	ctx context.Context,
	client *http.Client,
	endpoint, token, version, goos, arch, linuxFormat string,
) (*Package, error) {
	current := versionTag(version)
	if !semver.IsValid(current) {
		return nil, fmt.Errorf("invalid application version %q", version)
	}
	body, err := fetch(ctx, client, endpoint, "application/vnd.github+json", token)
	if err != nil {
		return nil, err
	}
	defer closeResponse(body)
	var releases []release
	if err := json.UnmarshalRead(io.LimitReader(body, 16<<20), &releases); err != nil {
		return nil, fmt.Errorf("reading releases: %w", err)
	}
	allowPrereleases := semver.Prerelease(current) != ""
	var newest *Package
	for _, r := range releases {
		if r.Draft || !semver.IsValid(r.Tag) || semver.Compare(r.Tag, current) <= 0 {
			continue
		}
		if (r.Prerelease || semver.Prerelease(r.Tag) != "") && !allowPrereleases {
			continue
		}
		if pkg := releasePackage(r, goos, arch, linuxFormat); pkg != nil {
			newest = pkg
			current = r.Tag
		}
	}
	return newest, nil
}

func releasePackage(r release, goos, arch, linuxFormat string) *Package {
	var best *Package
	bestRank := 0
	for _, a := range r.Assets {
		rank := packageRank(a.Name, goos, arch, linuxFormat)
		if rank <= bestRank || a.Size <= 0 || a.Size > 1<<30 || strings.ContainsAny(a.Name, `/\:`) {
			continue
		}
		digest, ok := strings.CutPrefix(a.Digest, "sha256:")
		if !ok || len(digest) != hex.EncodedLen(sha256.Size) {
			continue
		}
		pkg := &Package{Version: strings.TrimPrefix(r.Tag, "v"), name: a.Name, size: a.Size, assetID: a.ID,
			url: packagesURL + url.PathEscape(r.Tag) + "/" + url.PathEscape(a.Name)}
		if _, err := hex.Decode(pkg.digest[:], []byte(digest)); err != nil {
			continue
		}
		best, bestRank = pkg, rank
	}
	return best
}

func packageRank(name, goos, arch, linuxFormat string) int {
	switch goos {
	case "darwin":
		if !strings.HasPrefix(name, "gosthy-") || !strings.HasSuffix(name, ".dmg") {
			return 0
		}
		if strings.HasSuffix(name, "-"+arch+".dmg") {
			return 2
		}
		if !strings.HasSuffix(name, "-arm64.dmg") && !strings.HasSuffix(name, "-amd64.dmg") {
			return 1
		}
	case "windows":
		if strings.HasPrefix(name, "gosthy-setup-") && strings.HasSuffix(name, "-"+arch+".exe") {
			return 1
		}
	case "linux":
		if linuxFormat == "deb" && strings.HasPrefix(name, "gosthy_") && strings.HasSuffix(name, "_"+arch+".deb") {
			return 2
		}
		if linuxFormat == "rpm" && strings.HasPrefix(name, "gosthy-") &&
			(arch == "amd64" && strings.HasSuffix(name, ".x86_64.rpm") || arch == "arm64" && strings.HasSuffix(name, ".aarch64.rpm")) {
			return 2
		}
		if strings.HasPrefix(name, "gosthy-") && strings.HasSuffix(name, "-linux-"+arch+".tar.gz") {
			return 1
		}
	}
	return 0
}

func linuxPackage() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		data, err = os.ReadFile("/usr/lib/os-release")
		if err != nil {
			return ""
		}
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok || (key != "ID" && key != "ID_LIKE") {
			continue
		}
		for id := range strings.FieldsSeq(strings.Trim(value, `"'`)) {
			switch id {
			case "debian", "ubuntu":
				return "deb"
			case "fedora", "rhel", "centos", "suse", "opensuse":
				return "rpm"
			}
		}
	}
	return ""
}

// Download verifies the package before making it available in dir. A
// previously downloaded copy is reused when its size and digest match.
func (c Client) Download(ctx context.Context, p *Package, dir string, progress func(int)) (string, error) {
	endpoint := p.url
	if c.token != "" && p.assetID > 0 {
		endpoint = fmt.Sprintf("%s/assets/%d", releasesAPI, p.assetID)
	}
	return p.download(ctx, httpClient, endpoint, c.token, dir, progress)
}

func (p *Package) download(
	ctx context.Context,
	client *http.Client,
	endpoint, token, dir string,
	progress func(int),
) (string, error) {
	dir = filepath.Join(dir, p.Version)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, p.name)
	if p.matches(path) {
		return path, nil
	}
	body, err := fetch(ctx, client, endpoint, "application/octet-stream", token)
	if err != nil {
		return "", err
	}
	defer closeResponse(body)
	part, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return "", err
	}
	defer func() {
		if removeErr := os.Remove(part.Name()); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			log.Printf("removing partial update: %v", removeErr)
		}
	}()
	hash := sha256.New()
	reader := &progressReader{Reader: io.LimitReader(body, p.size+1), size: p.size, progress: progress}
	n, err := io.Copy(io.MultiWriter(part, hash), reader)
	if writeErr := errors.Join(err, part.Close()); writeErr != nil {
		return "", writeErr
	}
	if n != p.size || [sha256.Size]byte(hash.Sum(nil)) != p.digest {
		return "", errors.New("downloaded update does not match the release digest or size")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := os.Rename(part.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

func (p *Package) matches(path string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != p.size {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	hash := sha256.New()
	n, err := io.Copy(hash, io.LimitReader(file, p.size+1))
	return errors.Join(err, file.Close()) == nil && n == p.size && [sha256.Size]byte(hash.Sum(nil)) == p.digest
}

func fetch(ctx context.Context, client *http.Client, endpoint, accept, token string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "Gosthy")
	if token != "" && req.URL.Scheme == "https" && req.URL.Host == "api.github.com" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(req)
	if err != nil {
		if requestErr, ok := errors.AsType[*url.Error](err); ok {
			err = requestErr.Err
		}
		return nil, fmt.Errorf("requesting update data: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		closeResponse(response.Body)
		if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("%w: %s", ErrReleaseAccess, response.Status)
		}
		return nil, fmt.Errorf("update server returned %s", response.Status)
	}
	return response.Body, nil
}

func closeResponse(body io.ReadCloser) {
	if err := body.Close(); err != nil {
		log.Printf("closing update response: %v", err)
	}
}

type progressReader struct {
	io.Reader
	size, received int64
	percent        int
	progress       func(int)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.Reader.Read(b)
	p.received += int64(n)
	if percent := int(min(p.received*100/p.size, 99)); percent != p.percent {
		p.percent = percent
		if p.progress != nil {
			p.progress(percent)
		}
	}
	return n, err
}
