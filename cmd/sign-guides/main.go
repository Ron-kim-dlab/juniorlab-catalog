// Sign locally built guide snapshots. Never store the signing key in Git.
package main

import (
	"crypto/ed25519"
	"encoding/json"
	"flag"
	c "github.com/Ron-kim-dlab/juniorlab-catalog"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func main() {
	key := flag.String("key", "", "external Ed25519 key")
	dir := flag.String("dir", "", "directory of slug.commit, slug.zip and slug.bundle files")
	rev := flag.Int("revision", 0, "increasing course revision")
	tag := flag.String("tag", "", "default guide release tag")
	flag.Parse()
	if *dir == "" || *rev < 1 || *tag == "" {
		log.Fatal("supply -dir -revision -tag -key")
	}
	k, e := os.ReadFile(*key)
	check(e)
	if len(k) != ed25519.PrivateKeySize {
		log.Fatal("invalid signing key")
	}
	r := c.Release{Camp: 7, Revision: *rev, Tag: *tag, Expires: time.Now().UTC().AddDate(0, 6, 0), Files: map[string]c.Asset{}, Guides: map[string]c.Guide{}}
	for _, slug := range c.GuideNames() {
		base := filepath.Join(*dir, slug)
		b, e := c.Read(base+".commit", 128)
		check(e)
		g := c.Guide{Tag: *tag, Commit: strings.TrimSpace(string(b))}
		if t, e := c.Read(base+".tag", 128); e == nil {
			g.Tag = strings.TrimSpace(string(t))
		} else if !os.IsNotExist(e) {
			check(e)
		}
		r.Guides[slug] = g
		for _, ext := range []string{".zip", ".bundle"} {
			b, e = c.Read(base+ext, c.MaxFile)
			check(e)
			r.Files[slug+ext] = c.Describe(b)
		}
	}
	r.Commit = r.Guides[c.CommonGuide].Commit
	msg, e := json.Marshal(r)
	check(e)
	raw, e := json.MarshalIndent(c.Signed{Release: r, Signature: ed25519.Sign(ed25519.PrivateKey(k), msg)}, "", "  ")
	check(e)
	_, e = c.VerifyCourse(raw, true)
	check(e)
	check(c.Save(filepath.Join(*dir, "guides.json"), append(raw, '\n')))
}
