package catalog

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"testing"
	"time"
)

func TestReleaseValidation(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	a := App{Product: Product, Version: "0.3.1", Expires: time.Now().Add(time.Hour), Files: map[string]Asset{WinFile: Describe([]byte("test")), MacFile: Describe([]byte("test"))}}
	seal := func(x App) []byte {
		p, _ := json.Marshal(x)
		raw, _ := json.Marshal(SignedApp{x, ed25519.Sign(key, p)})
		return raw
	}
	raw := seal(a)
	if _, e := verifyApp(raw, true, pub); e != nil {
		t.Fatal(e)
	}
	if _, e := VerifyApp(raw, true); e == nil {
		t.Fatal("untrusted issuer")
	}
	a.Expires = time.Now().Add(-time.Hour)
	if _, e := verifyApp(seal(a), true, pub); e == nil {
		t.Fatal("expired update")
	}
	for _, version := range []string{"", "1.0.0/../", "00.3.1", "1.0", "1.5.6.0"} {
		if VersionNumber(version) >= 0 {
			t.Fatal(version)
		}
	}
	if VersionNumber("0.10.0") <= VersionNumber("0.9.99") {
		t.Fatal("version order")
	}
}
