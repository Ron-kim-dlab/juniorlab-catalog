package lab

import (
	"strings"
	"testing"
)

func TestDedicatedReleases(t *testing.T) {
	want := map[string]string{"practice.zip": "miniauto", "A.zip": "bigeye", "AMac.zip": "bigeye", "RobotArm-dependencies.zip": "robotarm-lab", "B.zip": "robotarm-lab", "C.zip": "lerobot-studio"}
	for _, f := range All {
		if repo, ok := want[f.Name]; ok {
			if !strings.HasPrefix(f.URL, "https://github.com/Ron-kim-dlab/"+repo+"-release/releases/download/") || !strings.HasSuffix(f.URL, "/"+f.Name) {
				t.Fatal(f.URL)
			}
			delete(want, f.Name)
		}
	}
	if len(want) > 0 {
		t.Fatal(want)
	}
}
