package catalog

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestAnonymous(t *testing.T) {
	old := publicClient.Transport
	defer func() { publicClient.Transport = old }()
	for _, test := range []struct {
		code       int
		body, dest string
		err        error
	}{
		{200, "ok", "", nil}, {403, "", "", ErrDenied}, {404, "", "", ErrNotFound},
		{302, "", "http://github.com/file", ErrDenied}, {302, "", "https://example.net/file", ErrDenied},
	} {
		publicClient.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != catalogBase+"camps/7/manifest.json" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
				t.Fatal("unexpected request")
			}
			w := httptest.NewRecorder()
			w.Header().Set("Location", test.dest)
			w.WriteHeader(test.code)
			io.WriteString(w, test.body)
			return w.Result(), nil
		})
		b, e := GetManifest(context.Background())
		if !errors.Is(e, test.err) || string(b) != test.body {
			t.Fatal(test, e)
		}
	}
	publicClient.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		io.WriteString(w, strings.Repeat("a", MaxManifest+1))
		return w.Result(), nil
	})
	if _, e := GetManifest(context.Background()); e == nil {
		t.Fatal("accepted oversized response")
	}
}
