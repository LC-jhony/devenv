package publisher

func init() {
	latestFuncs["postgres"] = latestPostgres
	lineSources["postgres"] = lineSource{eol: "postgresql"}
	displayNames["postgres"] = "PostgreSQL"
}

// latestPostgres: última minor de cada major desde postgresql.org/versions.json.
func latestPostgres(s *Source, lines []string) (map[string]string, error) {
	var majors []struct {
		Major       string `json:"major"`
		LatestMinor string `json:"latestMinor"`
	}
	if err := s.JSON(s.URLs.Postgres+"/versions.json", &majors); err != nil {
		return nil, err
	}
	var all []string
	for _, m := range majors {
		all = append(all, m.Major+"."+m.LatestMinor)
	}
	return newestPerLine(lines, all), nil
}
