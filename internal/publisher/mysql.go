package publisher

import (
	"fmt"
	"strings"
)

func init() {
	latestFuncs["mysql"] = latestMySQL
	lineSources["mysql"] = lineSource{eol: "mysql", ltsOnly: true}
	displayNames["mysql"] = "MySQL"
}

// latestMySQL: última release de cada línea desde los tags de mysql/mysql-server.
func latestMySQL(s *Source, lines []string) (map[string]string, error) {
	out := map[string]string{}
	for _, line := range lines {
		var refs []struct {
			Ref string `json:"ref"`
		}
		url := fmt.Sprintf("%s/repos/mysql/mysql-server/git/matching-refs/tags/mysql-%s.", s.URLs.GitHub, line)
		if err := s.JSON(url, &refs); err != nil {
			return nil, err
		}
		var vs []string
		for _, r := range refs {
			vs = append(vs, strings.TrimPrefix(r.Ref, "refs/tags/mysql-"))
		}
		for l, v := range newestPerLine([]string{line}, vs) {
			out[l] = v
		}
	}
	return out, nil
}
