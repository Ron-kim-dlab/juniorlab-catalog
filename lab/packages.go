// Package lab pins all installable artifacts at build time. Classroom servers
// can serve bytes but cannot choose executables, commands, hashes or URLs.
package lab

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const Path = "/v1/lab/sha256/"

//go:embed artifacts.json
var raw []byte

//go:embed package_index.json
var CoreIndex []byte

//go:embed library_index.json
var LibIndex []byte

type File struct {
	Name, Group, OS, URL, SHA string
	Size                      int64
}

var All []File
var ByHash = map[string]File{}

func init() {
	if e := json.Unmarshal(raw, &All); e != nil {
		panic(e)
	}
	for _, f := range All {
		if b, e := hex.DecodeString(f.SHA); e != nil || len(b) != 32 || f.Name != filepath.Base(f.Name) || f.Size < 1 {
			panic("invalid tool metadata")
		}
		ByHash[f.SHA] = f
	}
}
func (f File) Fits(os string) bool { return f.OS == "all" || f.OS == os }
func valid(r io.Reader, f File) bool {
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(r, f.Size+1))
	return e == nil && n == f.Size && hex.EncodeToString(h.Sum(nil)) == f.SHA
}
func (f File) Check(path string) bool {
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || st.Size() != f.Size {
		return false
	}
	r, e := os.Open(path)
	if e != nil {
		return false
	}
	defer r.Close()
	return valid(r, f)
}
func local(u *url.URL) bool {
	ip := net.ParseIP(u.Hostname())
	return u.Scheme == "http" && ip.To4() != nil && (ip.IsPrivate() || ip.IsLoopback()) && u.User == nil && u.RawQuery == "" && u.Fragment == ""
}
func external(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Hostname() {
	case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "downloads.arduino.cc":
		return true
	}
	return false
}

var ErrDenied = errors.New("접근이 차단되었습니다")

func (f File) fetch(ctx context.Context, addr, dst string, lan bool, progress func(int64)) error {
	req, e := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if e != nil {
		return e
	}
	if lan && !local(req.URL) || !lan && !external(req.URL) {
		return ErrDenied
	}
	timeout := 20 * time.Second
	if lan {
		timeout = 4 * time.Second
	}
	tr := &http.Transport{DialContext: (&net.Dialer{Timeout: timeout}).DialContext, ResponseHeaderTimeout: timeout, DisableCompression: true, DisableKeepAlives: true, TLSHandshakeTimeout: timeout}
	if !lan {
		tr.Proxy = http.ProxyFromEnvironment
	}
	client := http.Client{Transport: tr, Timeout: 15 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if lan || len(via) > 5 || !external(r.URL) {
			return ErrDenied
		}
		return nil
	}}
	req.Header.Set("User-Agent", "JuniorLab/7")
	r, e := client.Do(req)
	if e != nil {
		if errors.Is(e, ErrDenied) {
			return ErrDenied
		}
		return errors.New("연결 실패")
	}
	defer r.Body.Close()
	if r.StatusCode == 401 || r.StatusCode == 403 || r.StatusCode == 451 {
		return ErrDenied
	}
	if r.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", r.StatusCode)
	}
	if r.ContentLength >= 0 && r.ContentLength != f.Size {
		return errors.New("파일 크기 불일치")
	}
	w, e := os.CreateTemp(filepath.Dir(dst), ".part-")
	if e != nil {
		return e
	}
	defer os.Remove(w.Name())
	var out io.Writer = w
	if progress != nil {
		out = &meter{w: w, show: progress}
	}
	ok := valid(io.TeeReader(r.Body, out), f)
	if e = w.Close(); e != nil {
		return e
	}
	if !ok {
		return errors.New("설치 파일 무결성 확인 실패")
	}
	if progress != nil {
		progress(f.Size)
	}
	return os.Rename(w.Name(), dst)
}
func (f File) Obtain(ctx context.Context, folder, mirror string, online bool) (string, string, error) {
	return f.ObtainProgress(ctx, folder, mirror, online, nil)
}

type meter struct {
	w     io.Writer
	total int64
	last  time.Time
	show  func(int64)
}

func (m *meter) Write(b []byte) (int, error) {
	n, e := m.w.Write(b)
	m.total += int64(n)
	if time.Since(m.last) > 300*time.Millisecond {
		m.last = time.Now()
		m.show(m.total)
	}
	return n, e
}
func (f File) ObtainProgress(ctx context.Context, folder, mirror string, online bool, progress func(int64)) (string, string, error) {
	dst := filepath.Join(folder, f.Name)
	if f.Check(dst) {
		return dst, "저장본", nil
	}
	if e := os.MkdirAll(folder, 0700); e != nil {
		return "", "", e
	}
	err := errors.New("설치 파일이 없습니다")
	if mirror != "" {
		err = f.fetch(ctx, mirror+Path+f.SHA, dst, true, progress)
		if err == nil {
			return dst, "서버", nil
		}
		if errors.Is(err, ErrDenied) {
			return "", "", err
		}
	}
	if online && f.URL != "" {
		err = f.fetch(ctx, f.URL, dst, false, progress)
		if err == nil {
			return dst, "인터넷", nil
		}
	}
	return "", "", fmt.Errorf("%s: %w", f.Name, err)
}
