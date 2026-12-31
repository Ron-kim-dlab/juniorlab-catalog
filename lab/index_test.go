package lab

import (
	"bytes"
	c "github.com/Ron-kim-dlab/juniorlab-catalog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSignedCatalog(t *testing.T) {
	idx, raw := Cached("")
	if len(idx.Files) != len(All) {
		t.Fatal("outdated index")
	}
	for i, f := range All {
		if idx.Files[i] != f {
			t.Fatal("re-sign index", i)
		}
	}
	bad := bytes.Clone(raw)
	bad[len(raw)/2] ^= 1
	if _, err := VerifyIndex(bad); err == nil {
		t.Fatal("tampering")
	}
	for _, b := range [][]byte{bad, raw} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != IndexPath {
				t.Error(r.URL.Path)
			}
			w.Write(b)
		}))
		_, data, src, err := Resolve(t.Context(), t.TempDir(), s.URL, false)
		s.Close()
		if err != nil || !bytes.Equal(data, raw) || (src == "서버") != bytes.Equal(b, raw) {
			t.Fatal(src, err)
		}
	}
}

func TestCacheRepair(t *testing.T) {
	payload := []byte("valid")
	f := File{Name: "file.zip", Size: 5, SHA: c.Digest(payload)}
	dir := t.TempDir()
	path := filepath.Join(dir, f.Name)
	if err := os.WriteFile(path, []byte("wrong"), 0600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(payload) }))
	defer srv.Close()
	var progress int64
	if _, src, err := f.ObtainProgress(t.Context(), dir, srv.URL, false, func(n int64) { progress = n }); err != nil || src != "서버" || progress != 5 || !f.Check(path) {
		t.Fatal(src, err, progress)
	}
	if _, src, err := f.Obtain(t.Context(), dir, "", false); err != nil || src != "저장본" {
		t.Fatal(src, err)
	}
}
