package publisher

func init() {
	latestFuncs["cloudflared"] = latestcloudflared
	lineSources["cloudflared"] = lineSource{github: "cloudflare/cloudflared"}
	displayNames["cloudflared"] = "cloudflared"
}

// latestcloudflared: última release estable de cloudflare/cloudflared en GitHub.
func latestcloudflared(s *Source, lines []string) (map[string]string, error) {
	return githubReleases("cloudflare/cloudflared")(s, lines)
}
