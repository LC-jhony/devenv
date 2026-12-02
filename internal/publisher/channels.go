package publisher

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Niveles de canal, de menor a mayor.
type Level int

const (
	Experimental Level = iota + 1
	Beta
	Stable
)

var channelNames = map[Level]string{Experimental: "experimental", Beta: "beta", Stable: "stable"}

type Placed struct {
	Published
	Kind          string
	Level         Level
	Why           string
	Prerelease    bool
	Yanked        string
	Next          Level
	NextAt        time.Time
	NeedsDecision bool
}

// Place calcula el canal de cada build en un instante. Los temporizadores no se guardan:
// se derivan de la fecha de publicación, channels.json y el reloj.
func Place(builds []Published, d *Decisions, patch, betaAfter time.Duration, now time.Time) []Placed {
	sorted := append([]Published(nil), builds...)
	sort.Slice(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.Package+a.Platform+a.Line != b.Package+b.Platform+b.Line {
			return a.Package+a.Platform+a.Line < b.Package+b.Platform+b.Line
		}
		if c := cmpVersion(a.Version, b.Version); c != 0 {
			return c < 0
		}
		return a.Build < b.Build
	})

	type group struct{ pkg, platform, line string }
	stableVersions := map[group][]string{}
	seenBuild := map[string]bool{}
	out := make([]Placed, 0, len(sorted))
	for _, b := range sorted {
		g := group{b.Package, b.Platform, b.Line}
		k := b.key()
		hold, held := d.Hold[k]
		ap := d.Approved[k]
		p := Placed{Published: b, Prerelease: !stableVersion.MatchString(b.Version), Yanked: d.Yanked[k]}
		published := b.Asset.CreatedAt
		rebuild := seenBuild[b.Package+" "+b.Platform+" "+b.Version]
		seenBuild[b.Package+" "+b.Platform+" "+b.Version] = true
		olderStable := false
		for _, v := range stableVersions[g] {
			if cmpVersion(v, b.Version) < 0 {
				olderStable = true
			}
		}
		timer := func(at time.Time, to string) (bool, string) {
			if held {
				return false, "en espera: " + hold
			}
			if !now.Before(at) {
				return true, ""
			}
			return false, fmt.Sprintf("%s el %s", to, at.Format(time.RFC3339))
		}

		switch {
		case published.Before(d.Baseline):
			p.Kind, p.Level, p.Why = "baseline", Stable, "publicado antes de la línea base"
		case p.Prerelease:
			p.Kind = "prerelease"
			if held {
				p.Level, p.Why = Experimental, "en espera: "+hold
			} else {
				p.Level, p.Why = Beta, "los pre-releases se quedan en beta"
			}
		case olderStable && !rebuild:
			p.Kind, p.Level = "patch", Beta
			if ap.Stable != nil {
				p.Level, p.Why = Stable, "aprobado para stable"
			} else if ok, why := timer(published.Add(patch), "stable"); ok {
				p.Level, p.Why = Stable, "parche, stable tras "+patch.String()
			} else {
				p.Why = why
				if !held {
					p.Next, p.NextAt = Stable, published.Add(patch)
				}
			}
		default:
			p.Kind, p.Level = "new", Experimental
			if ap.Beta != nil {
				p.Level, p.Why = Beta, "aprobado para beta"
			} else if ok, why := timer(published.Add(betaAfter), "beta"); ok {
				p.Level, p.Why = Beta, "beta tras "+betaAfter.String()+" sin decisión; a stable solo con aprobación"
				p.NeedsDecision = true
			} else {
				p.Why = "esperando aprobación; " + why
				p.NeedsDecision = true
				if !held {
					p.Next, p.NextAt = Beta, published.Add(betaAfter)
				}
			}
			switch {
			case ap.Stable != nil:
				p.Level, p.Why, p.NeedsDecision = Stable, "aprobado para stable", false
				p.Next, p.NextAt = 0, time.Time{}
			case ap.Beta != nil:
				if ok, why := timer(ap.Beta.Add(patch), "stable"); ok {
					p.Level, p.Why = Stable, "aprobado para beta, stable tras "+patch.String()
				} else {
					p.Why = "aprobado para beta; " + why
					if !held {
						p.Next, p.NextAt = Stable, ap.Beta.Add(patch)
					}
				}
			}
		}
		if p.Level == Stable {
			stableVersions[g] = append(stableVersions[g], b.Version)
		}
		out = append(out, p)
	}
	return out
}

// StatusReport genera el informe "Ready for testing" y la lista de builds que esperan decisión.
func StatusReport(all []Placed, repo string, now time.Time) (string, []string) {
	var b strings.Builder
	fmt.Fprintf(&b, "# Listo para probar (%s)\n\n", repo)
	rows := []Placed{}
	for _, p := range all {
		if p.NeedsDecision || p.Next != 0 || p.Yanked != "" {
			rows = append(rows, p)
		}
	}
	if len(rows) == 0 {
		b.WriteString("Nada pendiente.\n")
		return b.String(), nil
	}
	fmt.Fprintln(&b, "| Build | Tipo | Canal | Sin decisión | Acción |\n|---|---|---|---|---|")
	var waiting []string
	for _, p := range rows {
		without := "-"
		action := "-"
		if p.NeedsDecision {
			without = channelNames[p.Next]
			action = "promote-" + channelNames[p.Next]
			waiting = append(waiting, p.key())
		} else if p.Next != 0 {
			without = channelNames[p.Next]
			action = p.NextAt.Format(time.RFC3339)
		}
		if p.Yanked != "" {
			action = "yanked: " + p.Yanked
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", p.key(), p.Kind, channelNames[p.Level], without, action)
	}
	fmt.Fprintf(&b, "\n_Generado %s_\n", now.Format(time.RFC3339))
	return b.String(), waiting
}
