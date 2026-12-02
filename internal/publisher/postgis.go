package publisher

import (
	"regexp"
)

func init() {
	latestFuncs["postgis"] = latestPostGIS
	lineSources["postgis"] = lineSource{github: "postgis/postgis"}
	displayNames["postgis"] = "PostGIS"
}

// latestPostGIS: última versión estable de cada línea desde el directorio de fuentes
// de download.osgeo.org (s.URLs.PostGIS, configurable para espejos).
func latestPostGIS(s *Source, lines []string) (map[string]string, error) {
	page, err := s.Text(s.URLs.PostGIS)
	if err != nil {
		return nil, err
	}
	var vs []string
	for _, m := range regexp.MustCompile(`postgis-(\d+\.\d+\.\d+)\.tar\.gz"`).FindAllStringSubmatch(page, -1) {
		vs = append(vs, m[1])
	}
	return newestPerLine(lines, vs), nil
}
