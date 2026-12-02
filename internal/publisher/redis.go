package publisher

func init() {
	latestFuncs["redis"] = latestredis
	lineSources["redis"] = lineSource{github: "redis/redis"}
	displayNames["redis"] = "Redis"
}

// latestredis: última release estable de redis/redis en GitHub.
func latestredis(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("redis/redis")(s, lines)
}
