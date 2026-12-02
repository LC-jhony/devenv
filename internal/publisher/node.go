package publisher

import "strings"

func init() {
	latestFuncs["node"] = latestNode
	lineSources["node"] = lineSource{eol: "nodejs", evenMajors: true}
	displayNames["node"] = "Node.js"
}

// latestNode: última versión estable de cada línea desde nodejs.org/dist/index.json.
func latestNode(s *Source, lines []string) (map[string]string, error) {
	var rels []struct {
		Version string `json:"version"`
	}
	if err := s.JSON(s.URLs.Node+"/index.json", &rels); err != nil {
		return nil, err
	}
	var vs []string
	for _, r := range rels {
		vs = append(vs, strings.TrimPrefix(r.Version, "v"))
	}
	return newestPerLine(lines, vs), nil
}
