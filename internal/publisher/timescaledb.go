package publisher

func init() {
	latestFuncs["timescaledb"] = latesttimescaledb
	lineSources["timescaledb"] = lineSource{github: "timescale/timescaledb"}
	displayNames["timescaledb"] = "TimescaleDB"
}

// latesttimescaledb: última release estable de timescale/timescaledb en GitHub.
func latesttimescaledb(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("timescale/timescaledb")(s, lines)
}
