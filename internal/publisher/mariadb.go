package publisher

import "fmt"

func init() {
	latestFuncs["mariadb"] = latestMariaDB
	lineSources["mariadb"] = lineSource{eol: "mariadb", ltsOnly: true}
	displayNames["mariadb"] = "MariaDB"
}

// latestMariaDB: última release de cada línea desde downloads.mariadb.org.
func latestMariaDB(s *Source, lines []string) (map[string]string, error) {
	out := map[string]string{}
	for _, line := range lines {
		var r struct {
			Releases map[string]struct {
				ReleaseStatus string `json:"release_status"`
			} `json:"releases"`
		}
		if err := s.JSON(fmt.Sprintf("%s/rest-api/mariadb/%s/latest/", s.URLs.MariaDB, line), &r); err != nil {
			return nil, err
		}
		var vs []string
		for v := range r.Releases {
			vs = append(vs, v)
		}
		for l, v := range newestPerLine([]string{line}, vs) {
			out[l] = v
		}
	}
	return out, nil
}
