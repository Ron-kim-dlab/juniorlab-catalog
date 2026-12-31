package lab

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	c "github.com/Ron-kim-dlab/juniorlab-catalog"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const IndexPath = "/v1/lab/catalog.json"
const Origin = "https://raw.githubusercontent.com/Ron-kim-dlab/juniorlab-catalog/main/lab/stable.json"

//go:embed packages-public.hex
var public string

//go:embed stable.json
var embedded []byte

type Index struct {
	Revision          int
	Versions          map[string]string
	Files             []File
	Core, Lib, Serial []byte
	Checks            map[string]map[string]string
}
type SignedIndex struct {
	Payload   json.RawMessage
	Signature []byte
}

func VerifyIndex(raw []byte) (*Index, error) {
	var env SignedIndex
	key, _ := hex.DecodeString(strings.TrimSpace(public))
	var i Index
	if len(raw) > 2<<20 || json.Unmarshal(raw, &env) != nil || len(key) != 32 || !ed25519.Verify(key, env.Payload, env.Signature) || json.Unmarshal(env.Payload, &i) != nil || i.Revision < 1 || len(i.Files) == 0 || !json.Valid(i.Core) || !json.Valid(i.Lib) {
		return nil, errors.New("설치 목록 서명 또는 형식 오류")
	}
	names := map[string]bool{}
	for _, f := range i.Files {
		u, e := url.Parse(f.URL)
		h, he := hex.DecodeString(f.SHA)
		if e != nil || !external(u) || he != nil || len(h) != 32 || !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, "/\\:") || f.Size <= 0 || names[f.OS+"/"+f.Name] {
			return nil, errors.New("잘못된 설치 항목 " + f.Name)
		}
		names[f.OS+"/"+f.Name] = true
	}
	for _, k := range []string{"A", "B", "C", "miniauto", "cli", "avr", "esp32", "serial", "Adafruit NeoPixel", "Servo", "FastLED"} {
		if c.VersionNumber(i.Versions[k]) <= 0 {
			return nil, errors.New("잘못된 버전 " + k)
		}
	}
	for _, key := range []string{"A.zip", "AMac.zip", "B.zip", "C.zip", "Serial.zip"} {
		if len(i.Checks[key]) == 0 {
			return nil, errors.New("missing installation checks")
		}
	}
	return &i, nil
}
func Builtin() *Index {
	i, e := VerifyIndex(embedded)
	if e != nil {
		panic(e)
	}

	return i
}
func Cached(dir string) (*Index, []byte) {
	i := Builtin()
	if dir != "" {
		raw, e := c.Read(filepath.Join(dir, "packages.json"), 2<<20)
		if e == nil {
			if j, e := VerifyIndex(raw); e == nil && j.Revision > i.Revision {
				return j, raw
			}
		}
	}
	return i, embedded
}
func fetchIndex(ctx context.Context, addr string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if err != nil {
		return nil, err
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if addr != Origin {
		if !local(req.URL) {
			return nil, ErrDenied
		}
		tr.Proxy = nil
	}
	defer tr.CloseIdleConnections()
	client := http.Client{Transport: tr, Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return ErrDenied }}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == 403 || res.StatusCode == 451 {
		return nil, ErrDenied
	}
	if res.StatusCode != 200 {
		return nil, errors.New("catalog unavailable")
	}
	return io.ReadAll(io.LimitReader(res.Body, (2<<20)+1))
}

// Resolve never trusts unsigned, older or conflicting revisions.
func Resolve(ctx context.Context, dir, mirror string, online bool) (*Index, []byte, string, error) {
	best, raw := Cached(dir)
	source := "저장본"
	urls := []string{}
	if mirror != "" {
		urls = append(urls, strings.TrimSuffix(mirror, "/")+IndexPath)
	}
	if online {
		urls = append(urls, Origin)
	}
	for _, addr := range urls {
		b, e := fetchIndex(ctx, addr)
		if errors.Is(e, ErrDenied) && addr != Origin {
			return best, raw, source, e
		}
		if e != nil {
			continue
		}
		n, e := VerifyIndex(b)
		if e != nil || n.Revision < best.Revision || n.Revision == best.Revision && c.Digest(b) != c.Digest(raw) {
			continue
		}
		if n.Revision > best.Revision {
			if err := os.MkdirAll(dir, 0700); err != nil {
				return best, raw, source, err
			}
			lock := filepath.Join(dir, "catalog.lock")
			if err := os.Mkdir(lock, 0700); err != nil {
				return best, raw, source, err
			}
			defer os.Remove(lock)
			old, prior := Cached(dir)
			if old.Revision >= n.Revision {
				return old, prior, source, nil
			}
			if err := c.Save(filepath.Join(dir, "packages.json"), b); err != nil {
				return best, raw, source, err
			}
		}
		source = "서버"
		if addr == Origin {
			source = "GitHub"
		}
		return n, b, source, nil
	}
	return best, raw, source, nil
}
