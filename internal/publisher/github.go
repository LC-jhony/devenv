package publisher

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Release struct {
	TagName    string    `json:"tag_name"`
	Draft      bool      `json:"draft"`
	Prerelease bool      `json:"prerelease"`
	CreatedAt  time.Time `json:"published_at"`
	Assets     []Asset   `json:"assets"`
}

type Asset struct {
	Name               string    `json:"name"`
	Size               int64     `json:"size"`
	Digest             string    `json:"digest"`
	BrowserDownloadURL string    `json:"browser_download_url"`
	CreatedAt          time.Time `json:"created_at"`
}

type releaseInfo struct {
	LTS json.RawMessage `json:"lts"`
}

func (r releaseInfo) isLTS() bool {
	var codename string
	return json.Unmarshal(r.LTS, &codename) == nil && codename != ""
}

func listReleases(src *Source, repo string) ([]Release, error) {
	var all []Release
	for page := 1; ; page++ {
		var batch []Release
		url := fmt.Sprintf("%s/repos/%s/releases?per_page=100&page=%d", src.URLs.GitHub, repo, page)
		if err := src.JSON(url, &batch); err != nil {
			return nil, err
		}
		for _, r := range batch {
			if !r.Draft {
				all = append(all, r)
			}
		}
		if len(batch) < 100 {
			return all, nil
		}
	}
}

var tagPattern = regexp.MustCompile(`^([a-z][a-z0-9]*(?:-[a-z][a-z0-9]*)*)-(\d[0-9A-Za-z.+]*)$`)
var assetPattern = regexp.MustCompile(`^build([1-9][0-9]*)-([a-z0-9][a-z0-9.-]*)\.(?:tar\.gz|zip)$`)

func AssetName(pkg, version string, build int, platform, ext string) string {
	return fmt.Sprintf("%s-%s-build%d-%s.%s", pkg, version, build, platform, ext)
}

func parseAsset(tag, name string) (int, string, bool) {
	rest, ok := strings.CutPrefix(name, tag+"-")
	if !ok {
		return 0, "", false
	}
	m := assetPattern.FindStringSubmatch(rest)
	if m == nil {
		return 0, "", false
	}
	n, err := strconv.Atoi(m[1])
	return n, m[2], err == nil
}

// sha256Of usa el digest que publica GitHub; si no está, descarga el asset.
func sha256Of(src *Source, a Asset) (string, error) {
	if d, ok := strings.CutPrefix(a.Digest, "sha256:"); ok && len(d) == 64 {
		return d, nil
	}
	rc, err := src.Open(a.BrowserDownloadURL)
	if err != nil {
		return "", err
	}
	defer rc.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(rc, 4<<30)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Published es un build publicado en un release.
type Published struct {
	Package, Version, Platform string
	Build                      int
	Line                       string
	LTS                        bool
	Asset                      Asset
}

func (p Published) key() string {
	return fmt.Sprintf("%s-%s-build%d-%s", p.Package, p.Version, p.Build, p.Platform)
}

// PublishedFor lista los builds publicados en los releases del repositorio.
func PublishedFor(src *Source, v *Versions, repo string) ([]Published, error) {
	return publishedBuilds(src, v, repo)
}

func publishedBuilds(src *Source, v *Versions, repo string) ([]Published, error) {
	releases, err := listReleases(src, repo)
	if err != nil {
		return nil, err
	}
	var builds []Published
	for _, r := range releases {
		parts := tagPattern.FindStringSubmatch(r.TagName)
		if parts == nil || r.Prerelease {
			continue
		}
		pkg, ver := parts[1], parts[2]
		// versions.json es la única fuente de qué se publica: ignora releases
		// de herramientas que ya no están en el catálogo (php y php-exts son
		// sintéticos y no viven en Packages).
		if pkg != "php" && pkg != "php-exts" {
			if _, _, ok := v.configOf(pkg); !ok {
				continue
			}
		}
		var info releaseInfo
		for _, a := range r.Assets {
			if a.Name == r.TagName+".json" {
				rc, err := src.Open(a.BrowserDownloadURL)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", a.Name, err)
				}
				err = json.NewDecoder(io.LimitReader(rc, 1<<16)).Decode(&info)
				rc.Close()
				if err != nil {
					return nil, fmt.Errorf("%s: %w", a.Name, err)
				}
			}
		}
		for _, a := range r.Assets {
			if n, platform, ok := parseAsset(r.TagName, a.Name); ok {
				builds = append(builds, Published{Package: pkg, Version: ver, Platform: platform,
					Build: n, Line: lineOf(v, pkg, ver), LTS: info.isLTS(), Asset: a})
			}
		}
	}
	return builds, nil
}
