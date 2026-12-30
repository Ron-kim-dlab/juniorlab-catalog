package catalog

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestServerRelease(t *testing.T) {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	orig := ServerBuild{ServerProduct, "0.5.0", time.Now().Add(time.Hour), Describe([]byte("signed file"))}
	sign := func(b ServerBuild) []byte {
		m, _ := json.Marshal(b)
		signed, _ := json.Marshal(SignedServer{b, ed25519.Sign(priv, m)})
		return signed
	}
	raw := sign(orig)
	if _, err := verifyServer(raw, pub); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyServer(raw); err == nil {
		t.Fatal("accepted other signer")
	}
	for _, mutate := range []func(*ServerBuild){
		func(b *ServerBuild) { b.Product = Product },
		func(b *ServerBuild) { b.Version = "../latest" },
		func(b *ServerBuild) { b.Expires = time.Now().Add(-time.Second) },
		func(b *ServerBuild) { b.Exe.Size = MaxApp + 1 },
		func(b *ServerBuild) { b.Exe.SHA256 = "../test" },
	} {
		b := orig
		mutate(&b)
		if _, err := verifyServer(sign(b), pub); err == nil {
			t.Fatal("accepted invalid build", b)
		}
	}
	var s SignedServer
	json.Unmarshal(raw, &s)
	s.Build.Version = "4.0.0"
	changed, _ := json.Marshal(s)
	if _, err := verifyServer(changed, pub); err == nil {
		t.Fatal("tampered release")
	}
}
func TestIndependentServerChannel(t *testing.T) {
	old := publicClient.Transport
	defer func() { publicClient.Transport = old }()
	publicClient.Transport = fakeTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != catalogBase+"server/stable.json" || req.Header.Get("Authorization") != "" {
			t.Fatal(req.URL)
		}
		w := httptest.NewRecorder()
		w.Write([]byte("test"))
		return w.Result(), nil
	})
	if _, e := GetServerIndex(context.Background()); e != nil {
		t.Fatal(e)
	}
	if _, e := GetServerFile(context.Background(), []byte("{}")); e == nil {
		t.Fatal("accepted unsigned file")
	}
}
