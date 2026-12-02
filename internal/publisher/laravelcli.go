package publisher

func init() {
	latestFuncs["laravelcli"] = latestlaravelcli
	lineSources["laravelcli"] = lineSource{github: "laravel/cli-releases"}
	displayNames["laravelcli"] = "the Laravel CLI"
}

// latestlaravelcli: última release estable de laravel/cli-releases en GitHub.
func latestlaravelcli(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("laravel/cli-releases")(s, lines)
}
