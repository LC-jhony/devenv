package publisher

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Build es un paquete/versión/plataforma pendiente de publicar.
type Build struct {
	Package  string `json:"package"`
	Version  string `json:"version"`
	Platform string `json:"platform"`
	Build    int    `json:"build"`
	Optional bool   `json:"optional,omitempty"`
}

type Plan struct {
	PHPMacOS       []Build
	PHPLinux       []Build
	PHPExtsWindows []Build
	Builds         []Build
	Extensions     []Build
	Mirrors        []Build
}

func (p Plan) Any() bool {
	return len(p.PHPMacOS)+len(p.PHPLinux)+len(p.PHPExtsWindows)+
		len(p.Builds)+len(p.Extensions)+len(p.Mirrors) > 0
}

// WriteTo escribe el formato de $GITHUB_OUTPUT.
func (p Plan) WriteOutput(w io.Writer) error {
	groups := []struct {
		name string
		list []Build
	}{
		{"php_macos", p.PHPMacOS}, {"php_linux", p.PHPLinux},
		{"php_exts_windows", p.PHPExtsWindows},
		{"builds", p.Builds}, {"extensions", p.Extensions}, {"mirrors", p.Mirrors},
	}
	for _, g := range groups {
		list := g.list
		if list == nil {
			list = []Build{}
		}
		b, err := json.Marshal(list)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s=%s\n", g.name, b); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "any=%t\n", p.Any())
	return err
}

type PlanOptions struct {
	Repo        string
	PHPVersions string // separadas por coma; sustituyen la última versión de cada minor
	Packages    string // separadas por coma; vacío = todas
}

// MakePlan calcula qué builds faltan. Los problemas de una fuente upstream se escriben en log
// pero no detienen el resto de paquetes.
func MakePlan(src *Source, v *Versions, opt PlanOptions, log io.Writer) (*Plan, error) {
	if log == nil {
		log = io.Discard
	}
	selected := func(name string) bool {
		return opt.Packages == "" || strings.Contains(","+opt.Packages+",", ","+name+",")
	}
	releases, err := listReleases(src, opt.Repo)
	if err != nil {
		return nil, err
	}
	newest := map[string]int{}
	for _, r := range releases {
		for _, a := range r.Assets {
			if n, platform, ok := parseAsset(r.TagName, a.Name); ok {
				key := r.TagName + " " + platform
				if n > newest[key] {
					newest[key] = n
				}
			}
		}
	}
	needed := func(b Build) bool {
		name := AssetName(b.Package, b.Version, b.Build, b.Platform, PlatformExt(b.Platform))
		if newest[b.Package+"-"+b.Version+" "+b.Platform] >= b.Build {
			fmt.Fprintf(log, "publicado  %s\n", name)
			return false
		}
		fmt.Fprintf(log, "a construir %s\n", name)
		return true
	}

	p := &Plan{}
	macOSPHP := map[string]string{}
	macOSVersion := func(minor string) (string, error) {
		if v, ok := macOSPHP[minor]; ok {
			return v, nil
		}
		latest, err := latestPHP(src, minor)
		macOSPHP[minor] = latest
		return latest, err
	}

	var windowsPHP map[string]string
	if selected("php") || selected("php-exts") {
		windowsPHP, err = latestWindowsPHP(src, v.PHP.Windows.Minors)
		if err != nil {
			fmt.Fprintf(log, "::warning::php windows: %v\n", err)
		}
	}
	windowsVersion := func(minor string) (string, bool) {
		ver, ok := windowsPHP[minor]
		if !ok && windowsPHP != nil {
			fmt.Fprintf(log, "::warning::php windows: no hay build de PHP %s en windows.php.net\n", minor)
		}
		if ok && newMinorRC.MatchString(ver) {
			if released, err := macOSVersion(minor); err == nil && !newMinorRC.MatchString(released) {
				fmt.Fprintf(log, "esperando  PHP %s para Windows (windows.php.net sigue en %s)\n", released, ver)
				return "", false
			}
		}
		return ver, ok
	}

	if selected("php") {
		phpVersions := splitList(opt.PHPVersions)
		if len(phpVersions) == 0 {
			for _, minor := range v.PHP.MacOS.Minors {
				latest, err := macOSVersion(minor)
				if err != nil {
					return nil, err
				}
				phpVersions = append(phpVersions, latest)
			}
		}
		for _, ver := range phpVersions {
			b := Build{Package: "php", Version: strings.TrimSpace(ver), Platform: "macos-arm64", Build: v.PHP.MacOS.Build}
			if needed(b) {
				p.PHPMacOS = append(p.PHPMacOS, b)
			}
		}
		linuxVersions := splitList(opt.PHPVersions)
		if len(linuxVersions) == 0 {
			for _, minor := range v.PHP.Linux.Minors {
				latest, err := macOSVersion(minor)
				if err != nil {
					return nil, err
				}
				linuxVersions = append(linuxVersions, latest)
			}
		}
		for _, ver := range linuxVersions {
			for _, platform := range linuxPlatforms {
				b := Build{Package: "php", Version: strings.TrimSpace(ver), Platform: platform, Build: v.PHP.Linux.Build}
				if needed(b) {
					p.PHPLinux = append(p.PHPLinux, b)
				}
			}
		}
		if opt.PHPVersions == "" {
			for _, minor := range v.PHP.Windows.Minors {
				if ver, ok := windowsVersion(minor); ok {
					b := Build{Package: "php", Version: ver, Platform: "windows-x64", Build: v.PHP.Windows.Build}
					if needed(b) {
						p.Mirrors = append(p.Mirrors, b)
					}
				}
			}
		}
	}

	if selected("php-exts") {
		for _, minor := range v.PHP.Windows.Minors {
			ver, _ := windowsVersion(minor)
			b := Build{Package: "php-exts", Version: minor, Platform: "windows-x64",
				Build: v.PHP.Windows.Extensions.Build, Optional: newMinorRC.MatchString(ver)}
			if needed(b) {
				p.PHPExtsWindows = append(p.PHPExtsWindows, b)
			}
		}
	}

	for _, name := range v.packageNames() {
		if !selected(name) {
			continue
		}
		cfg := v.Packages[name]
		versions, problems := latestVersions(src, name, cfg)
		for _, msg := range problems {
			fmt.Fprintf(log, "::warning::%s\n", msg)
		}
		for _, ver := range versions {
			for _, platform := range Platforms {
				c, ok := cfg.Platforms[platform]
				if !ok || c.Upstream != "" {
					continue
				}
				if majors := cfg.majors(platform); len(majors) > 0 {
					for _, major := range majors {
						b := Build{Package: name + "-pg" + major, Version: ver, Platform: platform, Build: c.Build}
						if needed(b) {
							p.Extensions = append(p.Extensions, b)
						}
					}
					continue
				}
				b := Build{Package: name, Version: ver, Platform: platform, Build: c.Build}
				if !needed(b) {
					continue
				}
				if c.How == "build" {
					p.Builds = append(p.Builds, b)
				} else {
					p.Mirrors = append(p.Mirrors, b)
				}
			}
		}
		for _, platform := range Platforms {
			c, ok := cfg.Platforms[platform]
			if !ok || c.Upstream == "" {
				continue
			}
			for _, major := range cfg.majors(platform) {
				ver, err := upstreamFuncs[c.Upstream](src, name, major)
				if err != nil {
					fmt.Fprintf(log, "::warning::%s para PostgreSQL %s en %s: %v\n", name, major, platform, err)
					continue
				}
				inLines := false
				for _, l := range cfg.Lines {
					if inLine(ver, l) {
						inLines = true
						break
					}
				}
				if !inLines {
					fmt.Fprintf(log, "::warning::%s %s para PostgreSQL %s en %s no está en ninguna línea\n", name, ver, major, platform)
					continue
				}
				b := Build{Package: name + "-pg" + major, Version: ver, Platform: platform, Build: c.Build}
				if needed(b) {
					p.Extensions = append(p.Extensions, b)
				}
			}
		}
	}
	return p, nil
}

func splitList(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
