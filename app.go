package catalog

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Software releases have a separate trust root from classroom material.
//
//go:embed launcher-public.hex
var launcherKey string

const AppPath = "/v1/launcher/stable/"
const AppIndex = "launcher.json"
const WinFile = "JuniorLabLauncher.exe"
const MacFile = "JuniorLabLauncher-Mac.zip"
const MaxApp = 64 << 20
const Product = "kr.dlab.juniorlab7.launcher/stable/1"

type App struct {
	Product string
	Version string
	Expires time.Time
	Files   map[string]Asset
}
type SignedApp struct {
	App       App
	Signature []byte
}

var semantic = regexp.MustCompile("^(0|[1-9][0-9]{0,5})[.](0|[1-9][0-9]{0,5})[.](0|[1-9][0-9]{0,5})$")

func VersionNumber(v string) int64 {
	if !semantic.MatchString(v) {
		return -1
	}
	var n int64
	for _, s := range strings.Split(v, ".") {
		i, _ := strconv.Atoi(s)
		n = n*1000000 + int64(i)
	}
	return n
}
func VerifyApp(raw []byte, online bool) (App, error) {
	key, e := hex.DecodeString(strings.TrimSpace(launcherKey))
	if e != nil {
		return App{}, e
	}
	return verifyApp(raw, online, key)
}
func verifyApp(raw []byte, online bool, key ed25519.PublicKey) (App, error) {
	var s SignedApp
	if len(raw) > MaxManifest || json.Unmarshal(raw, &s) != nil {
		return App{}, errors.New("invalid app manifest")
	}
	a := s.App
	msg, e := json.Marshal(a)
	if e != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, msg, s.Signature) {
		return App{}, errors.New("invalid release signature")
	}
	if a.Product != Product || VersionNumber(a.Version) <= 0 || len(a.Files) != 2 {
		return App{}, errors.New("invalid app release")
	}
	if online && !a.Expires.After(time.Now()) {
		return App{}, errors.New("expired app release")
	}
	for _, n := range []string{WinFile, MacFile} {
		f := a.Files[n]
		if f.Size <= 0 || f.Size > MaxApp || !regexp.MustCompile("^[a-f0-9]{64}$").MatchString(f.SHA256) {
			return App{}, errors.New("invalid app asset")
		}
	}
	return a, nil
}

func GetAppIndex(ctx context.Context) ([]byte, error) {
	return get(ctx, releaseBase+"juniorlab-catalog/releases/latest/download/"+AppIndex, MaxManifest)
}
func GetAppFile(ctx context.Context, a App, n string) ([]byte, error) {
	if VersionNumber(a.Version) <= 0 || (n != WinFile && n != MacFile) || a.Files[n].Size > MaxApp {
		return nil, errors.New("unknown launcher package")
	}
	addr := fmt.Sprintf("%sjuniorlab-catalog/releases/download/launcher-v%s/%s", releaseBase, a.Version, n)
	b, e := get(ctx, addr, a.Files[n].Size)
	if e != nil {
		return nil, e
	}
	if !a.Files[n].Valid(b) {
		return nil, errors.New("launcher hash mismatch")
	}
	return b, nil
}
