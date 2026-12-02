package publisher

func init() {
	latestFuncs["laradumps"] = latestLaradumps
	lineSources["laradumps"] = lineSource{github: "laradumps/laradumps-go"}
	displayNames["laradumps"] = "LaraDumps"
}

// latestLaradumps: última release estable de laradumps/laradumps-go en GitHub.
// El repo no publica assets binarios: solo tags vX.Y.Z, por eso se compila (build.sh).
func latestLaradumps(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("laradumps/laradumps-go")(s, lines)
}
