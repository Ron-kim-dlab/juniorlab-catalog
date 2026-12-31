package main

import (
	"archive/zip"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	c "github.com/Ron-kim-dlab/juniorlab-catalog"
	"github.com/Ron-kim-dlab/juniorlab-catalog/lab"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func read(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
func main() {
	key := flag.String("key", "", "external signing key")
	dir := flag.String("dist", "", "verified student ZIP folder")
	serial := flag.String("serial", "", "Serial.zip")
	rev := flag.Int("revision", 0, "increasing revision")
	initKey := flag.Bool("init", false, "first use only")
	flag.Parse()
	if *initKey && string(read("lab/packages-public.hex")) == "pending" {
		pub, k, e := ed25519.GenerateKey(rand.Reader)
		must(e)
		f, e := os.OpenFile(*key, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		must(e)
		_, e = f.Write(k)
		must(e)
		must(f.Close())
		must(c.Save("lab/packages-public.hex", []byte(hex.EncodeToString(pub))))
		return
	}
	k := ed25519.PrivateKey(read(*key))
	if hex.EncodeToString(k.Public().(ed25519.PublicKey)) != strings.TrimSpace(string(read("lab/packages-public.hex"))) {
		panic("wrong signing key")
	}
	idx := lab.Index{Revision: *rev, Files: lab.All, Core: lab.CoreIndex, Lib: lab.LibIndex, Serial: read(*serial), Checks: map[string]map[string]string{}}
	must(json.Unmarshal(read("lab/versions.json"), &idx.Versions))
	for _, n := range []string{"A.zip", "AMac.zip", "B.zip", "C.zip", "Serial.zip"} {
		path := filepath.Join(*dir, n)
		if n == "Serial.zip" {
			path = *serial
		} else {
			ok := false
			for _, f := range lab.All {
				if f.Name == n && f.Check(path) && strings.Contains(f.URL, "/v"+idx.Versions[f.Group]+"/") {
					ok = true
				}
			}
			if !ok {
				panic("check release hash/version " + n)
			}
		}
		z, e := zip.OpenReader(path)
		must(e)
		files := map[string]string{}
		for _, f := range z.File {
			if f.FileInfo().IsDir() {
				continue
			}
			r, e := f.Open()
			must(e)
			b, e := io.ReadAll(r)
			must(e)
			must(r.Close())
			files[f.Name] = c.Digest(b)
		}
		must(z.Close())
		idx.Checks[n] = files
	}
	data, e := json.Marshal(idx)
	must(e)
	raw, e := json.Marshal(lab.SignedIndex{Payload: data, Signature: ed25519.Sign(k, data)})
	must(e)
	_, e = lab.VerifyIndex(raw)
	must(e)
	if old, err := lab.VerifyIndex(read("lab/stable.json")); err == nil && old.Revision >= *rev {
		panic("increase revision")
	}
	must(c.Save("lab/stable.json", raw))
}
