package publisher

func init() {
	latestFuncs["valkey"] = latestvalkey
	lineSources["valkey"] = lineSource{github: "valkey-io/valkey"}
	displayNames["valkey"] = "Valkey"
}

// latestvalkey: última release estable de valkey-io/valkey en GitHub.
func latestvalkey(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("valkey-io/valkey")(s, lines)
}
