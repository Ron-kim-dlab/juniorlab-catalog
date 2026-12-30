package lab

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestFallback(t *testing.T) {
	if os.Getenv("JL_INTERNET_TEST") != "1" {
		t.Skip("Opt-in GitHub and Arduino download")
	}
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	for _, n := range []string{"A.zip", "Servo-1.3.0.zip"} {
		found := false
		for _, f := range All {
			if f.Name != n {
				continue
			}
			found = true
			dir := t.TempDir()
			p, source, e := f.Obtain(context.Background(), dir, s.URL, true)
			if e != nil || source != "인터넷" || !f.Check(p) {
				t.Fatal(n, source, e)
			}
			_, source, e = f.Obtain(context.Background(), dir, "", false)
			if e != nil || source != "저장본" {
				t.Fatal(n, source, e)
			}
			t.Log(n, source)
		}
		if !found {
			t.Fatal(n)
		}
	}
}
