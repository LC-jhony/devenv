package publisher

func init() {
	latestFuncs["mongodb"] = latestMongoDB
	lineSources["mongodb"] = lineSource{eol: "mongodb"}
	displayNames["mongodb"] = "MongoDB"
}

// latestMongoDB: últimas versiones de producción desde downloads.mongodb.org/full.json.
func latestMongoDB(s *Source, lines []string) (map[string]string, error) {
	var r struct {
		Versions []struct {
			Version           string `json:"version"`
			ProductionRelease bool   `json:"production_release"`
		} `json:"versions"`
	}
	if err := s.JSON(s.URLs.MongoDB+"/full.json", &r); err != nil {
		return nil, err
	}
	var vs []string
	for _, v := range r.Versions {
		if v.ProductionRelease {
			vs = append(vs, v.Version)
		}
	}
	return newestPerLine(lines, vs), nil
}
