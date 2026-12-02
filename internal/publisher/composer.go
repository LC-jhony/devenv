package publisher

func init() {
	latestFuncs["composer"] = latestComposer
	lineSources["composer"] = lineSource{github: "composer/composer"}
	displayNames["composer"] = "Composer"
}

// latestComposer: última release estable de composer/composer en GitHub.
func latestComposer(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("composer/composer")(s, lines)
}
