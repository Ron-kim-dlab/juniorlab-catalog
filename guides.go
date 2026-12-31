package catalog

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

const GuidePath = "/v2/camps/7/guides.json"
const CommonGuide = "miniauto-guide"

type Guide struct{ Tag, Commit string }

func GuideName(group string) string {
	switch group {
	case "":
		return CommonGuide
	case "A":
		return "bigeye-guide"
	case "B":
		return "robotarm-lab-guide"
	case "C":
		return "lerobot-studio-guide"
	}
	return ""
}
func GuideNames() []string {
	return []string{CommonGuide, GuideName("A"), GuideName("B"), GuideName("C")}
}

var tagPattern = regexp.MustCompile("^v[0-9]+[.][0-9]+[.][0-9]+(-r[0-9]+)?$")
var commitPattern = regexp.MustCompile("^[0-9a-f]{40}$")

func (r Release) guideFiles() ([]string, error) {
	names := GuideNames()
	if len(r.Guides) != len(names) || r.Guides[CommonGuide].Commit != r.Commit {
		return nil, errors.New("missing guides or inconsistent commit")
	}
	var files []string
	for _, slug := range names {
		g := r.Guides[slug]
		if !tagPattern.MatchString(g.Tag) || !commitPattern.MatchString(g.Commit) {
			return nil, errors.New("invalid guide " + slug)
		}
		files = append(files, slug+".zip", slug+".bundle")
	}
	return files, nil
}
func VerifyCourse(raw []byte, online bool) (Release, error) { return verify(raw, online, true) }
func GetCourse(ctx context.Context) ([]byte, error) {
	return get(ctx, catalogBase+"camps/7/guides.json", MaxManifest)
}
func getGuide(ctx context.Context, r Release, name string) ([]byte, error) {
	names, err := r.guideFiles()
	if err != nil {
		return nil, err
	}
	for _, n := range names {
		if n != name {
			continue
		}
		a := r.Files[n]
		if a.Size <= 0 || a.Size > MaxFile {
			break
		}
		slug, _, _ := strings.Cut(n, ".")
		b, err := get(ctx, releaseBase+slug+"/releases/download/"+r.Guides[slug].Tag+"/"+n, a.Size)
		if err != nil {
			return nil, err
		}
		if !a.Valid(b) {
			return nil, errors.New("GitHub guide mismatch")
		}
		return b, nil
	}
	return nil, errors.New("unknown guide asset")
}
