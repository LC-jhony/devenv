package publisher

func init() {
	latestFuncs["meilisearch"] = latestmeilisearch
	lineSources["meilisearch"] = lineSource{github: "meilisearch/meilisearch"}
	displayNames["meilisearch"] = "Meilisearch"
}

// latestmeilisearch: última release estable de meilisearch/meilisearch en GitHub.
func latestmeilisearch(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("meilisearch/meilisearch")(s, lines)
}
