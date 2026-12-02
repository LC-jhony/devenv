package publisher

func init() {
	latestFuncs["rustfs"] = latestrustfs
	lineSources["rustfs"] = lineSource{github: "rustfs/rustfs"}
	displayNames["rustfs"] = "RustFS"
}

// latestrustfs: última release estable de rustfs/rustfs en GitHub.
func latestrustfs(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("rustfs/rustfs")(s, lines)
}
