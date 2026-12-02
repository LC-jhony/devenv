package publisher

func init() {
	latestFuncs["caddy"] = latestCaddy
	lineSources["caddy"] = lineSource{github: "caddyserver/caddy"}
	displayNames["caddy"] = "Caddy"
}

// latestCaddy: última release estable de caddyserver/caddy en GitHub.
// Caddy publica assets binarios por plataforma (caddy_<v>_<os>_<arch>.tar.gz|zip),
// por eso se distribuye como mirror (packages/caddy/mirror.sh).
func latestCaddy(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("caddyserver/caddy")(s, lines)
}
