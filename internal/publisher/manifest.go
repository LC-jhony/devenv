package publisher

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"devenv/internal/manifest"
)

var ManifestFiles = map[Level]string{
	Stable:       "manifest.json",
	Beta:         "manifest-beta.json",
	Experimental: "manifest-experimental.json",
}

// ChannelManifest lista, para cada paquete/versión/plataforma, el build más reciente del canal
// l o superior que no esté retirado (el más reciente retirado si todos lo están).
func ChannelManifest(all []Placed, l Level, now time.Time, v *Versions, sums map[string]string) manifest.Manifest {
	m := manifest.Manifest{
		Schema: 1, Channel: channelNames[l], Serial: now.Unix(), Generated: now,
		Expires: v.expiresIn(now), Packages: map[string]map[string]map[string]manifest.Entry{},
	}
	type slot struct{ pkg, ver, platform string }
	candidates := map[slot][]Placed{}
	for _, p := range all {
		if p.Level >= l {
			s := slot{p.Package, p.Version, p.Platform}
			candidates[s] = append(candidates[s], p)
		}
	}
	for s, ps := range candidates {
		sort.Slice(ps, func(i, j int) bool { return ps[i].Build > ps[j].Build })
		chosen := ps[0]
		yanked := map[string]string{}
		for i := len(ps) - 1; i >= 0; i-- {
			if ps[i].Yanked != "" {
				yanked[fmt.Sprint(ps[i].Build)] = ps[i].Yanked
			} else {
				chosen = ps[i]
			}
		}
		if len(yanked) == 0 {
			yanked = nil
		}
		if m.Packages[s.pkg] == nil {
			m.Packages[s.pkg] = map[string]map[string]manifest.Entry{}
		}
		if m.Packages[s.pkg][s.ver] == nil {
			m.Packages[s.pkg][s.ver] = map[string]manifest.Entry{}
		}
		a := chosen.Asset
		m.Packages[s.pkg][s.ver][s.platform] = manifest.Entry{
			Build: chosen.Build, URL: a.BrowserDownloadURL, SHA256: sums[a.Name],
			Size: a.Size, Published: a.CreatedAt, Prerelease: chosen.Prerelease,
			LTS: chosen.LTS, Yanked: yanked,
		}
	}
	return m
}

func countEntries(m manifest.Manifest) int {
	n := 0
	for _, vers := range m.Packages {
		for _, plats := range vers {
			n += len(plats)
		}
	}
	return n
}

type ManifestOptions struct {
	VersionsPath string
	ChannelsPath string
	Repo         string
	OutDir       string
	StatusPath   string
	DryRun       bool
}

// Generate calcula los canales y escribe los tres manifiestos con sus firmas.
func Generate(src *Source, v *Versions, d *Decisions, opt ManifestOptions, key ed25519.PrivateKey, out, log io.Writer) error {
	if out == nil {
		out = io.Discard
	}
	if log == nil {
		log = io.Discard
	}
	builds, err := publishedBuilds(src, v, opt.Repo)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Truncate(time.Second)
	all := Place(builds, d, v.patchWait(), v.betaWait(), now)

	if opt.StatusPath != "" {
		body, waiting := StatusReport(all, opt.Repo, now)
		if err := os.WriteFile(opt.StatusPath, []byte(body), 0o644); err != nil {
			return err
		}
		w := strings.Join(waiting, "\n")
		if w != "" {
			w += "\n"
		}
		if err := os.WriteFile(opt.StatusPath+".waiting", []byte(w), 0o644); err != nil {
			return err
		}
	}

	if opt.DryRun {
		fmt.Fprintln(out, "BUILD\tTIPO\tCANAL\tPOR QUÉ")
		for _, p := range all {
			why := p.Why
			if p.Yanked != "" {
				why += "; retirado: " + p.Yanked
			}
			fmt.Fprintf(out, "%s\t%s\t%s\t%s\n", p.key(), p.Kind, channelNames[p.Level], why)
		}
		for _, l := range []Level{Stable, Beta, Experimental} {
			fmt.Fprintf(out, "%s: %d entradas\n", ManifestFiles[l], countEntries(ChannelManifest(all, l, now, v, nil)))
		}
		return nil
	}

	if key == nil {
		var err error
		key, err = SigningKey()
		if err != nil {
			return err
		}
	}
	sums := map[string]string{}
	for _, p := range all {
		sum, err := sha256Of(src, p.Asset)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Asset.Name, err)
		}
		sums[p.Asset.Name] = sum
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return err
	}
	for _, l := range []Level{Stable, Beta, Experimental} {
		m := ChannelManifest(all, l, now, v, sums)
		data, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, data)) + "\n"
		name := filepath.Join(opt.OutDir, ManifestFiles[l])
		if err := os.WriteFile(name, data, 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(name+".sig", []byte(sig), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(log, "%s: %d entradas\n", ManifestFiles[l], countEntries(m))
	}
	return nil
}

// Verify comprueba firma, canal y expiración, igual que hace el cliente.
func Verify(pubPath, manifestPath, sigPath, channel string) error {
	pub, err := readBase64File(pubPath, ed25519.PublicKeySize)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(sigPath)
	if err != nil {
		return err
	}
	if err := manifest.Verify(data, sig, ed25519.PublicKey(pub)); err != nil {
		return err
	}
	var m manifest.Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	if channel != "" && m.Channel != channel {
		return fmt.Errorf("el manifiesto es del canal %q, no de %q", m.Channel, channel)
	}
	if !time.Now().Before(m.Expires) {
		return fmt.Errorf("el manifiesto expiró el %s", m.Expires.Format(time.DateOnly))
	}
	fmt.Printf("ok: %s, serial %d, %d paquetes, expira %s\n", m.Channel, m.Serial, countEntries(m), m.Expires.Format(time.DateOnly))
	return nil
}

func Keygen(pubPath string, w io.Writer) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(pubPath, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0o644); err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, base64.StdEncoding.EncodeToString(priv.Seed()))
	return err
}

func SigningKey() (ed25519.PrivateKey, error) {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("MANIFEST_SIGNING_KEY")))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("MANIFEST_SIGNING_KEY debe ser una semilla ed25519 en base64 (publisher keygen)")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func readBase64File(path string, size int) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(b) != size {
		return nil, fmt.Errorf("%s: se esperaban %d bytes en base64", path, size)
	}
	return b, nil
}
