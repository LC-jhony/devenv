package publisher

import (
	"archive/zip"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// upstreamFuncs busca la versión de una extensión en un upstream propio de la plataforma.
var upstreamFuncs = map[string]func(*Source, string, string) (string, error){
	"osgeo-bundle": osgeoBundleVersion,
}

var osgeoBundle = regexp.MustCompile(`postgis-bundle-pg(\d+)-(\d+\.\d+\.\d+)x64\.zip"`)
var pgroutingSQL = regexp.MustCompile(`(?:^|/)pgrouting--(\d+\.\d+\.\d+)\.sql$`)

func osgeoCurrentBundle(s *Source, major string) (string, string, error) {
	page, err := s.Text(s.URLs.OSGeo + "/pg" + major + "/")
	if err != nil {
		return "", "", err
	}
	version := ""
	for _, m := range osgeoBundle.FindAllStringSubmatch(page, -1) {
		if m[1] == major && (version == "" || cmpVersion(m[2], version) > 0) {
			version = m[2]
		}
	}
	if version == "" {
		return "", "", fmt.Errorf("no hay bundle de PostGIS para PostgreSQL %s en download.osgeo.org", major)
	}
	url := fmt.Sprintf("%s/pg%s/postgis-bundle-pg%s-%sx64.zip", s.URLs.OSGeo, major, major, version)
	return version, url, nil
}

// osgeoBundleVersion: versión de PostGIS (la del bundle) o de pgRouting (solo en los nombres
// de archivo), leyendo únicamente el directorio central del zip con peticiones range.
func osgeoBundleVersion(s *Source, extension, major string) (string, error) {
	version, url, err := osgeoCurrentBundle(s, major)
	if err != nil || extension == "postgis" {
		return version, err
	}
	if extension != "pgrouting" {
		return "", fmt.Errorf("el bundle de OSGeo no contiene %s", extension)
	}
	resp, err := s.Head(url)
	if err != nil {
		return "", err
	}
	size := resp.ContentLength
	resp.Body.Close()
	if size <= 0 {
		return "", fmt.Errorf("HEAD %s: tamaño desconocido", url)
	}
	zr, err := zip.NewReader(rangeReader{s: s, url: url}, size)
	if err != nil {
		return "", err
	}
	for _, f := range zr.File {
		if m := pgroutingSQL.FindStringSubmatch(strings.ReplaceAll(f.Name, "\\", "/")); m != nil {
			return m[1], nil
		}
	}
	return "", fmt.Errorf("no hay pgRouting en %s", url)
}

type rangeReader struct {
	s   *Source
	url string
}

func (r rangeReader) ReadAt(p []byte, off int64) (int, error) {
	b, err := r.s.Range(r.url, off, int64(len(p)))
	if err != nil {
		return 0, err
	}
	n := copy(p, b)
	if n < len(p) {
		return n, io.ErrUnexpectedEOF
	}
	return n, nil
}
