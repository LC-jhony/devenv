package publisher

func init() {
	latestFuncs["typesense"] = latesttypesense
	lineSources["typesense"] = lineSource{github: "typesense/typesense"}
	displayNames["typesense"] = "Typesense"
}

// latesttypesense: última release estable de typesense/typesense en GitHub.
func latesttypesense(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("typesense/typesense")(s, lines)
}
