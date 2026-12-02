package publisher

func init() {
	latestFuncs["pgvector"] = latestpgvector
	lineSources["pgvector"] = lineSource{github: "pgvector/pgvector"}
	displayNames["pgvector"] = "pgvector"
}

// latestpgvector: última release estable de pgvector/pgvector en GitHub.
func latestpgvector(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("pgvector/pgvector")(s, lines)
}
