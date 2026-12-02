package publisher

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Finding struct {
	Kind  string `json:"kind"` // line, eol, pins
	Title string `json:"title"`
	Body  string `json:"body"`
}

type eolCycle struct {
	Cycle       string          `json:"cycle"`
	ReleaseDate string          `json:"releaseDate"`
	EOL         json.RawMessage `json:"eol"`
	LTS         json.RawMessage `json:"lts"`
}

func (c eolCycle) eolSince(now time.Time) (string, bool) {
	var date string
	if json.Unmarshal(c.EOL, &date) == nil {
		t, err := time.Parse(time.DateOnly, date)
		return date, err == nil && !now.Before(t)
	}
	var b bool
	return "", json.Unmarshal(c.EOL, &b) == nil && b
}

func (c eolCycle) isLTS() bool {
	var b bool
	if json.Unmarshal(c.LTS, &b) == nil {
		return b
	}
	var date string
	return json.Unmarshal(c.LTS, &date) == nil && date != ""
}

func (s *Source) eolCycles(product string) ([]eolCycle, error) {
	var cycles []eolCycle
	err := s.JSON(fmt.Sprintf("%s/%s.json", s.URLs.EOL, product), &cycles)
	return cycles, err
}

func (s *Source) githubVersions(repo, prefix string) ([]string, error) {
	var rels []struct {
		TagName    string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := s.JSON(fmt.Sprintf("%s/repos/%s/releases?per_page=100", s.URLs.GitHub, repo), &rels); err != nil {
		return nil, err
	}
	var names []string
	for _, r := range rels {
		if !r.Draft && !r.Prerelease {
			names = append(names, r.TagName)
		}
	}
	if len(names) == 0 {
		var tags []struct {
			Name string `json:"name"`
		}
		if err := s.JSON(fmt.Sprintf("%s/repos/%s/tags?per_page=100", s.URLs.GitHub, repo), &tags); err != nil {
			return nil, err
		}
		for _, t := range tags {
			names = append(names, t.Name)
		}
	}
	var out []string
	for _, n := range names {
		if v := strings.TrimPrefix(strings.TrimPrefix(n, prefix), "v"); stableVersion.MatchString(v) {
			out = append(out, v)
		}
	}
	return out, nil
}

// lineSource describe de dónde saca `check` las líneas de un paquete: endoflife.date
// (eol) o releases de GitHub (github). Los campos se rellenan en cada tool.go.
type lineSource struct {
	eol        string
	github     string
	ltsOnly    bool
	evenMajors bool
}

// lineSources y displayNames se rellenan en el init() de cada herramienta (php.go, node.go, ...).
var lineSources = map[string]lineSource{}
var displayNames = map[string]string{}

func truncate(version string, parts int) string {
	p := strings.Split(version, ".")
	if len(p) > parts {
		p = p[:parts]
	}
	return strings.Join(p, ".")
}

func newestOf(vs []string) string {
	best := ""
	for _, v := range vs {
		if best == "" || cmpVersion(v, best) > 0 {
			best = v
		}
	}
	return best
}

type lineConfig struct {
	where string
	lines []string
	note  string
}

// Check busca líneas nuevas, fin de vida y pines desactualizados. Solo informa.
func Check(s *Source, v *Versions, phpBuildScript string, now time.Time) (findings []Finding, problems []string) {
	today := now.Format(time.DateOnly)
	lineFindings := func(name string, configs []lineConfig, cycles []eolCycle, upstream []string,
		rcs map[string]string, ltsOnly, evenMajors bool) {
		var all []string
		for _, c := range configs {
			all = append(all, c.lines...)
		}
		if len(all) == 0 {
			return
		}
		parts := len(strings.Split(all[0], "."))
		candidates := map[string]bool{}
		for _, c := range cycles {
			if c.ReleaseDate > today || (ltsOnly && !c.isLTS()) || !stableVersion.MatchString(c.Cycle) {
				continue
			}
			candidates[truncate(c.Cycle, parts)] = true
		}
		for _, u := range upstream {
			candidates[truncate(u, parts)] = true
		}
		var newLines []string
		for l := range candidates {
			major := strings.Split(l, ".")[0]
			if evenMajors && len(major) > 0 && (major[len(major)-1]-'0')%2 == 1 {
				continue
			}
			newLines = append(newLines, l)
		}
		sort.Slice(newLines, func(i, j int) bool { return cmpVersion(newLines[i], newLines[j]) < 0 })
		for _, l := range newLines {
			var missing []string
			for _, c := range configs {
				if len(c.lines) > 0 && !contains(c.lines, l) && cmpVersion(l, newestOf(c.lines)) > 0 {
					missing = append(missing, c.where+c.note)
				}
			}
			if len(missing) == 0 {
				continue
			}
			body := fmt.Sprintf("%s %s no se construye todavía: añade `%s` en %s, pruébalo en una rama y promuévelo cuando lo hayas probado (empieza en experimental).\n\nCierra el issue para omitir la línea; no se volverá a informar.", name, l, l, strings.Join(missing, ", "))
			if rc := rcs[l]; rc != "" {
				body = fmt.Sprintf("%s %s está en fase de release candidate (%s): añade `%s` en %s para construir sus RCs. Solo van a beta, nunca a stable.\n\nCierra el issue para omitir la línea.", name, l, rc, l, strings.Join(missing, ", "))
			}
			findings = append(findings, Finding{Kind: "line", Title: fmt.Sprintf("Nueva línea: %s %s", name, l), Body: body})
		}
		for _, c := range cycles {
			var in []string
			for _, cfg := range configs {
				if contains(cfg.lines, c.Cycle) {
					in = append(in, cfg.where)
				}
			}
			if len(in) == 0 {
				continue
			}
			if since, ok := c.eolSince(now); ok {
				when := ""
				if since != "" {
					when = " (desde " + since + ")"
				}
				findings = append(findings, Finding{Kind: "eol", Title: fmt.Sprintf("Fin de vida: %s %s", name, c.Cycle),
					Body: fmt.Sprintf("%s %s ya no recibe actualizaciones%s. Elimina `%s` de %s para dejar de ofrecerlo, o cierra el issue para conservarlo.", name, c.Cycle, when, c.Cycle, strings.Join(in, ", "))})
			}
		}
	}

	if cycles, err := s.eolCycles("php"); err != nil {
		problems = append(problems, "php: "+err.Error())
	} else {
		rcs := map[string]string{}
		var upstream []string
		if all, err := phpRCs(s); err != nil {
			problems = append(problems, "php release candidates: "+err.Error())
		} else {
			for _, rc := range all {
				if newMinorRC.MatchString(rc) {
					rcs[minorOf(rc)] = rc
					upstream = append(upstream, minorOf(rc))
				}
			}
		}
		for _, c := range cycles {
			if c.ReleaseDate != "" && c.ReleaseDate <= today {
				delete(rcs, c.Cycle)
			}
		}
		lineFindings("PHP", []lineConfig{
			{"`php.macos.minors`", v.PHP.MacOS.Minors, ""},
			{"`php.windows.minors`", v.PHP.Windows.Minors, " (comprueba las extensiones)"},
		}, cycles, upstream, rcs, false, false)
	}
	for _, pkg := range v.packageNames() {
		src, ok := lineSources[pkg]
		if !ok {
			problems = append(problems, pkg+": sin fuente de líneas")
			continue
		}
		var cycles []eolCycle
		var upstream []string
		var err error
		if src.eol != "" {
			cycles, err = s.eolCycles(src.eol)
		} else {
			upstream, err = s.githubVersions(src.github, "")
		}
		if err != nil {
			problems = append(problems, pkg+": "+err.Error())
			continue
		}
		name := displayNames[pkg]
		if name == "" {
			name = pkg
		}
		lineFindings(name, []lineConfig{{fmt.Sprintf("`packages.%s.lines`", pkg), v.Packages[pkg].Lines, ""}},
			cycles, upstream, nil, src.ltsOnly, src.evenMajors)
	}

	type pin struct{ name, current, repo, prefix, where, sameLine string }
	pins := []pin{
		{"static-php-cli", v.PHP.MacOS.SPC, "crazywhalecc/static-php-cli", "", "`php.macos.spc`", ""},
	}
	for _, lib := range []struct{ name, key, repo, prefix string }{
		{"GEOS", "GEOS_VERSION", "libgeos/geos", ""},
		{"PROJ", "PROJ_VERSION", "OSGeo/PROJ", ""},
		{"libxml2", "LIBXML2_VERSION", "GNOME/libxml2", "v"},
		{"Boost", "BOOST_VERSION", "boostorg/boost", "boost-"},
	} {
		if cur := envPin(v, lib.key); cur != "" {
			pins = append(pins, pin{lib.name, cur, lib.repo, lib.prefix, "`" + lib.key + "`", ""})
		}
	}
	for _, ext := range []struct{ name, repo string }{
		{"xdebug", "xdebug/xdebug"},
		{"opentelemetry", "open-telemetry/opentelemetry-php-instrumentation"},
	} {
		if m := regexp.MustCompile(ext.name + `-([0-9.]+)\.tgz`).FindStringSubmatch(phpBuildScript); m != nil {
			pins = append(pins, pin{ext.name + " (macOS)", m[1], ext.repo, "", "`packages/php/macos/build.sh`", ""})
		}
	}
	for name, e := range v.PHP.Windows.Extensions.FromSource {
		pins = append(pins, pin{name + " (Windows)", strings.TrimPrefix(e.Ref, "v"), e.Repo, "", "`php.windows.extensions.from_source." + name + ".ref`", ""})
	}
	if m := v.PHP.Windows.Extensions.MongoDB; m != "" {
		pins = append(pins, pin{"mongodb (Windows)", m, "mongodb/mongo-php-driver", "", "`php.windows.extensions.mongodb`", ""})
	}
	var rows []string
	for _, p := range pins {
		vs, err := s.githubVersions(p.repo, p.prefix)
		if err != nil {
			problems = append(problems, p.name+": "+err.Error())
			continue
		}
		if p.sameLine != "" {
			var in []string
			for _, x := range vs {
				if inLine(x, p.sameLine) {
					in = append(in, x)
				}
			}
			vs = in
		}
		if n := newestOf(vs); n != "" && cmpVersion(n, p.current) > 0 {
			rows = append(rows, fmt.Sprintf("| %s | %s | %s | %s |", p.name, p.current, n, p.where))
		}
	}
	if len(rows) > 0 {
		findings = append(findings, Finding{Kind: "pins", Title: "Actualizaciones disponibles para versiones fijadas",
			Body: "Están fijadas a una versión y upstream tiene una estable más nueva:\n\n| Qué | Fijada | Última | Dónde |\n|---|---|---|---|\n" + strings.Join(rows, "\n")})
	}
	return findings, problems
}

func contains(list []string, want string) bool {
	for _, x := range list {
		if x == want {
			return true
		}
	}
	return false
}

func envPin(v *Versions, key string) string {
	for _, name := range v.packageNames() {
		if value := v.Packages[name].Env[key]; value != "" {
			return value
		}
	}
	return ""
}
