// Package publisher implementa el lado productor del manifiesto firmado:
// planificar qué publicar, decidir canales, generar/firmar los tres manifiestos y verificarlos.
// Es el complemento de internal/manifest, que consume esos manifiestos.
package publisher

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Versions refleja versions.json: la única fuente de qué se construye.
type Versions struct {
	PHP      PHPConfig            `json:"php"`
	Packages map[string]PkgConfig `json:"packages"`
	Manifest struct {
		ExpiresDays int `json:"expires_days"`
	} `json:"manifest"`
	Channels struct {
		PatchHours    int `json:"patch_hours"`
		BetaAfterDays int `json:"beta_after_days"`
	} `json:"channels"`
}

type PHPConfig struct {
	MacOS   PHPPlatform   `json:"macos"`
	Linux   PHPPlatform   `json:"linux"`
	Windows WindowsConfig `json:"windows"`
}

type PHPPlatform struct {
	Minors           []string `json:"minors"`
	Build            int      `json:"build"`
	SPC              string   `json:"spc"`
	MinOS            string   `json:"min_os"`
	StaticExtensions string   `json:"static_extensions"`
	SharedExtensions string   `json:"shared_extensions"`
}

type WindowsConfig struct {
	Build      int      `json:"build"`
	Minors     []string `json:"minors"`
	Extensions struct {
		Build      int               `json:"build"`
		FromSource map[string]ExtRef `json:"from_source"`
		MongoDB    string            `json:"mongodb"`
	} `json:"extensions"`
}

type ExtRef struct {
	Repo   string            `json:"repo"`
	Ref    string            `json:"ref"`
	Refs   map[string]string `json:"refs"`
	MinPHP string            `json:"min_php"`
}

type PkgConfig struct {
	Lines         []string                  `json:"lines"`
	Platforms     map[string]PlatformConfig `json:"platforms"`
	Env           map[string]string         `json:"env"`
	PublishSource bool                      `json:"publish_source"`
	Postgres      []string                  `json:"postgres"`
	Requires      []string                  `json:"requires"`
}

type PlatformConfig struct {
	How      string   `json:"how"`
	Build    int      `json:"build"`
	Postgres []string `json:"postgres"`
	Upstream string   `json:"upstream"`
}

// Decisions refleja channels.json: solo lo que decidió una persona.
type Decisions struct {
	Baseline time.Time           `json:"baseline"`
	Approved map[string]Approval `json:"approved"`
	Hold     map[string]string   `json:"hold"`
	Yanked   map[string]string   `json:"yanked"`
}

type Approval struct {
	Beta   *time.Time `json:"beta,omitempty"`
	Stable *time.Time `json:"stable,omitempty"`
}

func LoadVersions(path string) (*Versions, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v Versions
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &v, v.Check()
}

func LoadDecisions(path string) (*Decisions, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d Decisions
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if d.Baseline.IsZero() {
		return nil, fmt.Errorf("%s: falta 'baseline'", path)
	}
	if d.Approved == nil {
		d.Approved = map[string]Approval{}
	}
	if d.Hold == nil {
		d.Hold = map[string]string{}
	}
	if d.Yanked == nil {
		d.Yanked = map[string]string{}
	}
	return &d, nil
}

func (v *Versions) Check() error {
	if v.Channels.PatchHours < 1 || v.Channels.BetaAfterDays < 1 {
		return fmt.Errorf("versions.json: channels.patch_hours y channels.beta_after_days deben estar definidos")
	}
	if v.Manifest.ExpiresDays < 1 {
		return fmt.Errorf("versions.json: manifest.expires_days debe estar definido")
	}
	for name, p := range v.Packages {
		if _, ok := latestFuncs[name]; !ok {
			return fmt.Errorf("versions.json: no hay consulta de versión para %q", name)
		}
		if len(p.Lines) == 0 {
			return fmt.Errorf("versions.json: %s no tiene líneas", name)
		}
		for platform, c := range p.Platforms {
			if PlatformExt(platform) == "" {
				return fmt.Errorf("versions.json: %s: plataforma desconocida %q", name, platform)
			}
			if c.How != "build" && c.How != "mirror" {
				return fmt.Errorf("versions.json: %s %s: how debe ser build o mirror", name, platform)
			}
			if c.Build < 1 {
				return fmt.Errorf("versions.json: %s %s: build debe ser >= 1", name, platform)
			}
			if c.Upstream != "" && upstreamFuncs[c.Upstream] == nil {
				return fmt.Errorf("versions.json: %s %s: upstream desconocido %q", name, platform, c.Upstream)
			}
			if len(p.majors(platform)) > 0 && c.How != "build" {
				return fmt.Errorf("versions.json: %s %s: una extensión debe ser build", name, platform)
			}
		}
	}
	return nil
}

var extensionPackage = regexp.MustCompile(`^(.+)-pg(\d+)$`)

func (p PkgConfig) majors(platform string) []string {
	if c, ok := p.Platforms[platform]; ok && c.Postgres != nil {
		return c.Postgres
	}
	return p.Postgres
}

func (v *Versions) configOf(pkg string) (string, PkgConfig, bool) {
	if p, ok := v.Packages[pkg]; ok {
		return pkg, p, true
	}
	if m := extensionPackage.FindStringSubmatch(pkg); m != nil {
		if p, ok := v.Packages[m[1]]; ok && len(p.Postgres) > 0 {
			return m[1], p, true
		}
	}
	return "", PkgConfig{}, false
}

func (v *Versions) packageNames() []string {
	out := make([]string, 0, len(v.Packages))
	for n := range v.Packages {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func (v *Versions) patchWait() time.Duration { return time.Duration(v.Channels.PatchHours) * time.Hour }
func (v *Versions) betaWait() time.Duration {
	return time.Duration(v.Channels.BetaAfterDays) * 24 * time.Hour
}

// PatchWait y BetaWait son los temporizadores configurados.
func (v *Versions) PatchWait() time.Duration { return v.patchWait() }
func (v *Versions) BetaWait() time.Duration  { return v.betaWait() }
func (v *Versions) expiresIn(now time.Time) time.Time {
	return now.AddDate(0, 0, v.Manifest.ExpiresDays)
}

// Platforms en el orden en que se planifican.
var Platforms = []string{"macos-arm64", "windows-x64", "linux-x64", "linux-arm64"}
var linuxPlatforms = []string{"linux-x64", "linux-arm64"}

func PlatformExt(platform string) string {
	switch platform {
	case "macos-arm64", "linux-x64", "linux-arm64":
		return "tar.gz"
	case "windows-x64":
		return "zip"
	}
	return ""
}

func inLine(version, line string) bool {
	return version == line || strings.HasPrefix(version, line+".")
}

// minorOf: 8.4.26 → 8.4, 8.6.0RC1 → 8.6.
func minorOf(version string) string {
	p := strings.SplitN(version, ".", 3)
	if len(p) < 2 {
		return version
	}
	return p[0] + "." + p[1]
}

func lineOf(v *Versions, pkg, version string) string {
	switch pkg {
	case "php":
		return minorOf(version)
	case "php-exts":
		return version
	}
	best := ""
	if _, p, ok := v.configOf(pkg); ok {
		for _, l := range p.Lines {
			if inLine(version, l) && len(l) > len(best) {
				best = l
			}
		}
	}
	if best != "" {
		return best
	}
	if i := strings.LastIndex(version, "."); i > 0 {
		return version[:i]
	}
	return version
}
