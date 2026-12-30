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
	"os"
	"os/exec"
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
}
type Signed struct {
	Release   Release
	Signature []byte
}

func Digest(data []byte) string     { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func Describe(b []byte) Asset       { return Asset{Digest(b), len(b)} }
func (a Asset) Valid(b []byte) bool { return a == Describe(b) }
func Verify(raw []byte, online bool) (Release, error) {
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
	if r.Camp != 7 || r.Revision < 1 || len(r.Files) != 2 || !regexp.MustCompile("^v[0-9]+[.][0-9]+[.][0-9]+(-r[0-9]+)?$").MatchString(r.Tag) || !regexp.MustCompile("^[0-9a-f]{40}$").MatchString(r.Commit) {
		return Release{}, errors.New("invalid camp, tag or commit")
	}
	for _, file := range []string{ZIP, Bundle} {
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

// A bounded buffer avoids caching HTML/error bodies or larger-than-approved releases.
type bounded struct {
	bytes.Buffer
	limit int
}

func (w *bounded) Write(p []byte) (int, error) {
	if w.Len()+len(p) > w.limit {
		return 0, errors.New("response too large")
	}
	return w.Buffer.Write(p)
}
func github(ctx context.Context, limit int, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GH_HOST=github.com", "GH_NO_UPDATE_NOTIFIER=1")
	b := &bounded{limit: limit}
	cmd.Stdout = b
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("GitHub CLI: check gh login, private repository permission and network (%w)", err)
	}
	return b.Bytes(), nil
}
func GetManifest(ctx context.Context) ([]byte, error) {
	return github(ctx, MaxManifest, "api", "--hostname", "github.com", "repos/"+Owner+"/juniorlab-catalog/contents/camps/7/manifest.json?ref=main", "-H", "Accept: application/vnd.github.raw+json")
}
func GetAsset(ctx context.Context, r Release, name string) ([]byte, error) {
	a, ok := r.Files[name]
	if !ok {
		return nil, errors.New("unknown asset")
	}
	b, e := github(ctx, a.Size, "release", "download", r.Tag, "--repo", "github.com/"+Repo, "--pattern", name, "--output", "-")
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
