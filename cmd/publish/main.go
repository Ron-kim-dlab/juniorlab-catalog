// Offline release signer. No private material belongs in a repository.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	c "github.com/Ron-kim-dlab/juniorlab-catalog"
	"log"
	"os"
	"path/filepath"
	"time"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func main() {
	key := flag.String("key", "", "private key path outside checkout")
	initKey := flag.Bool("init", false, "first-time key setup")
	dir := flag.String("artifacts", "", "directory with a ZIP and a full Git bundle")
	revision := flag.Int("revision", 0, "monotonically increasing revision")
	tag := flag.String("tag", "", "release tag")
	commit := flag.String("commit", "", "approved commit")
	flag.Parse()
	if *key == "" {
		log.Fatal("supply -key")
	}
	if *initKey {
		data, e := os.ReadFile("public.hex")
		check(e)
		if len(data) > 12 {
			log.Fatal("trust anchor already exists")
		}
		pub, priv, e := ed25519.GenerateKey(rand.Reader)
		check(e)
		f, e := os.OpenFile(*key, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		check(e)
		_, e = f.Write(priv)
		check(e)
		check(f.Close())
		check(c.Save("public.hex", []byte(hex.EncodeToString(pub)+"\n")))
		return
	}
	k, e := os.ReadFile(*key)
	check(e)
	if len(k) != ed25519.PrivateKeySize {
		log.Fatal("invalid key length")
	}
	r := c.Release{Camp: 7, Revision: *revision, Tag: *tag, Commit: *commit, Expires: time.Now().UTC().AddDate(0, 6, 0), Files: map[string]c.Asset{}}
	for _, n := range []string{c.ZIP, c.Bundle} {
		b, e := c.Read(filepath.Join(*dir, n), c.MaxFile)
		check(e)
		r.Files[n] = c.Describe(b)
	}
	msg, e := json.Marshal(r)
	check(e)
	data, e := json.MarshalIndent(c.Signed{Release: r, Signature: ed25519.Sign(ed25519.PrivateKey(k), msg)}, "", "  ")
	check(e)
	_, e = c.Verify(data, true)
	check(e)
	const path = "camps/7/manifest.json"
	if old, err := os.ReadFile(path); err == nil {
		prev, e := c.Verify(old, false)
		check(e)
		if *revision <= prev.Revision {
			log.Fatal("increment revision")
		}
	} else if !os.IsNotExist(err) {
		check(err)
	}
	check(c.Save(path, append(data, '\n')))
}
