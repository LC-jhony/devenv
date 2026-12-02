package publisher

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// stableVersion acepta versiones numéricas simples: 9, 30.2, 8.4.6. No pre-releases.
var stableVersion = regexp.MustCompile(`^\d+(\.\d+)*$`)

// newMinorRC: RC de una minor nueva (8.6.0RC3), no RC de un patch (8.4.27RC1).
var newMinorRC = regexp.MustCompile(`^\d+\.\d+\.0RC\d+$`)

var versionParts = regexp.MustCompile(`^(\d+(?:\.\d+)*)(.*)$`)
var suffixParts = regexp.MustCompile(`^[-.]?([A-Za-z]*)[-.]?(\d*)$`)

// cmpVersion compara versiones con pre-release: 8.6.0alpha1 < 8.6.0RC2 < 8.6.0RC10 < 8.6.0.
func cmpVersion(a, b string) int {
	ma, mb := versionParts.FindStringSubmatch(a), versionParts.FindStringSubmatch(b)
	if ma == nil || mb == nil {
		return strings.Compare(a, b)
	}
	as, bs := strings.Split(ma[1], "."), strings.Split(mb[1], ".")
	for i := 0; i < max(len(as), len(bs)); i++ {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(bs[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	switch sa, sb := ma[2], mb[2]; {
	case sa == sb:
		return 0
	case sa == "":
		return 1
	case sb == "":
		return -1
	}
	pa, pb := suffixParts.FindStringSubmatch(ma[2]), suffixParts.FindStringSubmatch(mb[2])
	if pa == nil || pb == nil {
		return strings.Compare(ma[2], mb[2])
	}
	if c := strings.Compare(strings.ToLower(pa[1]), strings.ToLower(pb[1])); c != 0 {
		return c // alpha < beta < rc
	}
	x, _ := strconv.Atoi(pa[2])
	y, _ := strconv.Atoi(pb[2])
	if x < y {
		return -1
	}
	if x > y {
		return 1
	}
	return 0
}

func newestPerLine(lines, candidates []string) map[string]string {
	out := map[string]string{}
	for _, c := range candidates {
		if !stableVersion.MatchString(c) {
			continue
		}
		for _, line := range lines {
			if inLine(c, line) && (out[line] == "" || cmpVersion(c, out[line]) > 0) {
				out[line] = c
			}
		}
	}
	return out
}

type lookup func(*Source, []string) (map[string]string, error)

// latestFuncs se rellena en el init() de cada herramienta (php.go, node.go, postgres.go, ...).
var latestFuncs = map[string]lookup{}

func githubReleases(repo string) lookup {
	return func(s *Source, lines []string) (map[string]string, error) {
		var rels []struct {
			TagName    string `json:"tag_name"`
			Draft      bool   `json:"draft"`
			Prerelease bool   `json:"prerelease"`
		}
		url := fmt.Sprintf("%s/repos/%s/releases?per_page=100", s.URLs.GitHub, repo)
		if err := s.JSON(url, &rels); err != nil {
			return nil, err
		}
		var tags []string
		for _, r := range rels {
			if !r.Draft && !r.Prerelease {
				tags = append(tags, strings.TrimPrefix(r.TagName, "v"))
			}
		}
		return newestPerLine(lines, tags), nil
	}
}

func githubTags(repo string) lookup {
	return func(s *Source, lines []string) (map[string]string, error) {
		var tags []struct {
			Name string `json:"name"`
		}
		url := fmt.Sprintf("%s/repos/%s/tags?per_page=100", s.URLs.GitHub, repo)
		if err := s.JSON(url, &tags); err != nil {
			return nil, err
		}
		var vs []string
		for _, t := range tags {
			vs = append(vs, strings.TrimPrefix(t.Name, "v"))
		}
		return newestPerLine(lines, vs), nil
	}
}

func latestVersions(s *Source, name string, p PkgConfig) (versions []string, problems []string) {
	found, err := latestFuncs[name](s, p.Lines)
	if err != nil {
		return nil, []string{fmt.Sprintf("%s: %v", name, err)}
	}
	for _, line := range p.Lines {
		if v, ok := found[line]; ok {
			versions = append(versions, v)
		} else {
			problems = append(problems, fmt.Sprintf("%s: no hay release para la línea %s", name, line))
		}
	}
	return versions, problems
}
