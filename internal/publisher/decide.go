package publisher

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Decide aplica una decisión a d y devuelve la descripción de los cambios.
// Rechaza decisiones vacías o que rompen las reglas (pre-release a stable, yank sin build).
func Decide(d *Decisions, all []Placed, action, target, reason string, now time.Time) ([]string, error) {
	if (action == "hold" || action == "yank") && reason == "" {
		return nil, fmt.Errorf("%s necesita un motivo", action)
	}
	var builds []Placed
	var err error
	if target == "all-pending" {
		switch action {
		case "promote-beta":
			builds = filterPlaced(all, func(p Placed) bool {
				return p.Level == Experimental && p.NeedsDecision && d.Hold[p.key()] == ""
			})
		case "promote-stable":
			builds = filterPlaced(all, func(p Placed) bool {
				return p.Level == Beta && !p.Prerelease && d.Hold[p.key()] == ""
			})
		default:
			return nil, fmt.Errorf("all-pending solo funciona con promote-beta y promote-stable")
		}
		if len(builds) == 0 {
			return nil, fmt.Errorf("nada esperando %s", action)
		}
	} else if builds, err = resolveTarget(all, target, action == "yank" || action == "unyank"); err != nil {
		return nil, err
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
	var changes []string
	changed := false
	for _, p := range builds {
		k := p.key()
		switch action {
		case "promote-beta", "promote-stable":
			want := Beta
			if action == "promote-stable" {
				want = Stable
			}
			if want == Stable && p.Prerelease {
				return nil, fmt.Errorf("%s es un pre-release: nunca va a stable", k)
			}
			if p.Level >= want {
				changes = append(changes, fmt.Sprintf("%s: ya está en %s", k, channelNames[p.Level]))
				continue
			}
			a := d.Approved[k]
			t := now
			if want == Beta {
				a.Beta = &t
			} else {
				a.Stable = &t
			}
			d.Approved[k] = a
			changed = true
			changes = append(changes, fmt.Sprintf("%s: aprobado para %s (antes %s)", k, channelNames[want], channelNames[p.Level]))
		case "hold":
			if p.Level == Stable {
				changes = append(changes, k+": ya es stable, la espera no tiene efecto")
				continue
			}
			d.Hold[k] = reason
			changed = true
			changes = append(changes, fmt.Sprintf("%s: en espera (%s)", k, reason))
		case "unhold":
			if _, ok := d.Hold[k]; !ok {
				changes = append(changes, k+": no estaba en espera")
				continue
			}
			delete(d.Hold, k)
			changed = true
			changes = append(changes, k+": ya no está en espera")
		case "yank":
			d.Yanked[k] = reason
			changed = true
			changes = append(changes, fmt.Sprintf("%s: retirado (%s)", k, reason))
		case "unyank":
			if _, ok := d.Yanked[k]; !ok {
				changes = append(changes, k+": no estaba retirado")
				continue
			}
			delete(d.Yanked, k)
			changed = true
			changes = append(changes, k+": ya no está retirado")
		default:
			return nil, fmt.Errorf("acción desconocida %q", action)
		}
	}
	if !changed {
		return nil, errors.New("nada que cambiar: " + strings.Join(changes, "; "))
	}
	return changes, nil
}

func resolveTarget(all []Placed, target string, exact bool) ([]Placed, error) {
	var hits []Placed
	var unnamed []string
	newest := map[string]Placed{}
	for _, p := range all {
		pv := p.Package + "-" + p.Version
		build := fmt.Sprintf("%s-build%d", pv, p.Build)
		switch target {
		case p.key(), build:
			hits = append(hits, p)
		case pv, pv + "-" + p.Platform:
			if exact {
				unnamed = append(unnamed, p.key())
				continue
			}
			if n, ok := newest[p.Platform]; !ok || p.Build > n.Build {
				newest[p.Platform] = p
			}
		}
	}
	for _, p := range newest {
		hits = append(hits, p)
	}
	if len(hits) == 0 {
		if len(unnamed) > 0 {
			sort.Strings(unnamed)
			return nil, fmt.Errorf("indica el número de build: %q es %s", target, strings.Join(unnamed, ", "))
		}
		return nil, fmt.Errorf("%q no nombra ningún build publicado", target)
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].key() < hits[j].key() })
	return hits, nil
}

func filterPlaced(all []Placed, keep func(Placed) bool) []Placed {
	var out []Placed
	for _, p := range all {
		if keep(p) {
			out = append(out, p)
		}
	}
	return out
}
