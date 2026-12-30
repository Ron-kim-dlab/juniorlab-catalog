package catalog

import (
	"bytes"
	"os"
	"testing"
)

func TestPublished(t *testing.T) {
	data, err := os.ReadFile("camps/7/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Verify(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(bytes.Replace(data, []byte(r.Commit), []byte("1234567890123456789012345678901234567890"), 1), false); err == nil {
		t.Fatal("tamper")
	}
	next := r
	next.Revision--
	if Accept(r, next) == nil {
		t.Fatal("rollback")
	}
	next = r
	next.Commit = "other"
	if Accept(r, next) == nil {
		t.Fatal("same revision changed")
	}
}
