package publisher

func init() {
	latestFuncs["rust"] = latestrust
	lineSources["rust"] = lineSource{github: "rust-lang/rust"}
	displayNames["rust"] = "Rust"
}

// latestrust: última release estable de rust-lang/rust en GitHub.
func latestrust(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("rust-lang/rust")(s, lines)
}
