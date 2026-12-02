package publisher

func init() {
	latestFuncs["pgrouting"] = latestpgrouting
	lineSources["pgrouting"] = lineSource{github: "pgRouting/pgrouting"}
	displayNames["pgrouting"] = "pgRouting"
}

// latestpgrouting: última release estable de pgRouting/pgrouting en GitHub.
func latestpgrouting(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("pgRouting/pgrouting")(s, lines)
}
