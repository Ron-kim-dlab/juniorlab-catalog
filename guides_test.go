package catalog

import (
	"context"
	"encoding/json"
	"os"
	"testing"
)

func TestGuidesAreIndependentOfSource(t *testing.T) {
	raw, e := os.ReadFile("camps/7/guides.json")
	if e != nil {
		t.Fatal(e)
	}
	r, e := VerifyCourse(raw, false)
	if e != nil || len(r.Files) != 8 {
		t.Fatal(e)
	}
	if _, e = Verify(raw, false); e == nil {
		t.Fatal("accepted guide as source")
	}
	old, e := os.ReadFile("camps/7/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = VerifyCourse(old, false); e == nil {
		t.Fatal("accepted source as guide")
	}
	if _, e = GetAsset(context.Background(), r, ZIP); e == nil {
		t.Fatal("allowed code asset")
	}
	var s Signed
	if e = json.Unmarshal(raw, &s); e != nil {
		t.Fatal(e)
	}
	delete(s.Release.Guides, CommonGuide)
	changed, _ := json.Marshal(s)
	if _, e = VerifyCourse(changed, false); e == nil {
		t.Fatal("accepted modified manifest")
	}
}
