// Package catalog is the only place which knows the trusted GitHub owner and release paths.
package catalog

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const Owner = "Ron-kim-dlab"
const Repo = Owner + "/miniauto"
const Service = "_juniorlab._tcp"
const ManifestPath = "/v1/camps/7/manifest.json"
const MaxFile = 16 << 20
const MaxManifest = 65536
const ZIP = "miniauto.zip"
const Bundle = "miniauto.bundle"

//go:embed public.hex
var public string

type Asset struct {
	SHA256 string
	Size   int
}
type Release struct {
	Camp     int
	Revision int
	Tag      string
	Commit   string
	Expires  time.Time
	Files    map[string]Asset
	Guides   map[string]Guide `json:",omitempty"`
}
type Signed struct {
	Release   Release
	Signature []byte
}

func Digest(data []byte) string     { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func Describe(b []byte) Asset       { return Asset{Digest(b), len(b)} }
func (a Asset) Valid(b []byte) bool { return a == Describe(b) }
func Verify(raw []byte, online bool) (Release, error) {
	return verify(raw, online, false)
}
func verify(raw []byte, online, guides bool) (Release, error) {
	var s Signed
	if len(raw) > MaxManifest || json.Unmarshal(raw, &s) != nil {
		return Release{}, errors.New("invalid manifest")
	}
	key, e := hex.DecodeString(strings.TrimSpace(public))
	msg, _ := json.Marshal(s.Release)
	if e != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, msg, s.Signature) {
		return Release{}, errors.New("catalog signature mismatch")
	}
	r := s.Release
	names := []string{ZIP, Bundle}
	if guides {
		var err error
		names, err = r.guideFiles()
		if err != nil {
			return Release{}, err
		}
	} else if r.Guides != nil {
		return Release{}, errors.New("unexpected guide manifest")
	}
	if r.Camp != 7 || r.Revision < 1 || len(r.Files) != len(names) || !regexp.MustCompile("^v[0-9]+[.][0-9]+[.][0-9]+(-r[0-9]+)?$").MatchString(r.Tag) || !regexp.MustCompile("^[0-9a-f]{40}$").MatchString(r.Commit) {
		return Release{}, errors.New("invalid camp, tag or commit")
	}
	for _, file := range names {
		a := r.Files[file]
		if a.Size <= 0 || a.Size > MaxFile || !regexp.MustCompile("^[0-9a-f]{64}$").MatchString(a.SHA256) {
			return Release{}, errors.New("invalid asset")
		}
	}
	if online && time.Now().After(r.Expires) {
		return Release{}, errors.New("expired catalog")
	}
	return r, nil
}
func Accept(old, next Release) error {
	if next.Revision < old.Revision {
		return errors.New("older revision")
	}
	if old.Revision == next.Revision {
		a, _ := json.Marshal(old)
		b, _ := json.Marshal(next)
		if !bytes.Equal(a, b) {
			return errors.New("same revision with different contents")
		}
	}
	return nil
}

const catalogBase = "https://raw.githubusercontent.com/" + Owner + "/juniorlab-catalog/main/"
const releaseBase = "https://github.com/" + Owner + "/"

var ErrDenied = errors.New("server denied access")
var ErrNotFound = errors.New("release not found")

// Anonymous, fixed-origin GETs. Never consult gh, Git credentials, cookies or a shell.
func allowed(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Hostname() {
	case "raw.githubusercontent.com", "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	}
	return false
}

var publicClient = &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if len(via) > 4 || !allowed(req.URL) {
		return ErrDenied
	}
	return nil
}}

func get(ctx context.Context, addr string, limit int) ([]byte, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if e != nil || !allowed(req.URL) || limit < 1 {
		return nil, errors.New("invalid download request")
	}
	req.Header.Set("User-Agent", "JuniorLab/7")
	req.Header.Set("Accept", "application/octet-stream,application/json,text/plain")
	resp, e := publicClient.Do(req)
	if e != nil {
		// Do not return the temporary signed URL in error messages.
		var ue *url.Error
		if errors.As(e, &ue) {
			return nil, fmt.Errorf("GitHub connection: %w", ue.Err)
		}
		return nil, e
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case 401, 403, 451:
		return nil, ErrDenied
	case 404:
		return nil, ErrNotFound
	default:
		return nil, fmt.Errorf("GitHub HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > int64(limit) || strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		return nil, errors.New("unexpected GitHub response")
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if e != nil {
		return nil, e
	}
	if len(b) == 0 || len(b) > limit {
		return nil, errors.New("unexpected response size")
	}
	return b, nil
}
func GetManifest(ctx context.Context) ([]byte, error) {
	return get(ctx, catalogBase+"camps/7/manifest.json", MaxManifest)
}
func GetAsset(ctx context.Context, r Release, name string) ([]byte, error) {
	if r.Guides != nil {
		return getGuide(ctx, r, name)
	}
	a, ok := r.Files[name]
	if !ok || (name != ZIP && name != Bundle) || !regexp.MustCompile("^v[0-9]+[.][0-9]+[.][0-9]+(-r[0-9]+)?$").MatchString(r.Tag) || a.Size > MaxFile {
		return nil, errors.New("unknown asset")
	}
	b, e := get(ctx, releaseBase+"miniauto/releases/download/"+r.Tag+"/"+name, a.Size)
	if e != nil {
		return nil, e
	}
	if !a.Valid(b) {
		return nil, errors.New("GitHub asset mismatch")
	}
	return b, nil
}
func Save(path string, b []byte) error {
	dir := filepath.Dir(path)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".pending-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	err := f.Close()
	if e != nil {
		return e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func Read(path string, n int) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, int64(n)+1))
	if len(b) > n {
		return nil, errors.New("file too large")
	}
	return b, e
}
