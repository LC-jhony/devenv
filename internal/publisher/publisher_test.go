package publisher

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testSource(t *testing.T, h http.Handler) (*Source, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	s := NewSource("")
	s.URLs.GitHub = srv.URL
	s.URLs.PHPNet = srv.URL
	s.URLs.WindowsPHP = srv.URL
	s.URLs.EOL = srv.URL
	s.URLs.Postgres = srv.URL
	s.URLs.MariaDB = srv.URL
	s.URLs.MongoDB = srv.URL
	s.URLs.Node = srv.URL
	s.URLs.OSGeo = srv.URL
	s.URLs.PostGIS = srv.URL
	return s, srv
}

func TestParseAssetAndAssetName(t *testing.T) {
	tag := "php-8.4.26"
	if got := AssetName("php", "8.4.26", 2, "linux-x64", "tar.gz"); got != "php-8.4.26-build2-linux-x64.tar.gz" {
		t.Fatal(got)
	}
	got := AssetName("php", "8.4.26", 2, "linux-x64", "tar.gz")
	n, platform, ok := parseAsset(tag, got)
	if !ok || n != 2 || platform != "linux-x64" {
		t.Fatalf("parseAsset: %d %s %v", n, platform, ok)
	}
	if _, _, ok := parseAsset(tag, "php-8.4.26.json"); ok {
		t.Fatal("un json no es un asset de build")
	}
}

func TestCmpVersion(t *testing.T) {
	pairs := []struct {
		a, b string
		want int
	}{
		{"8.4.10", "8.4.9", 1},
		{"8.10", "8.4", 1},
		{"8.6.0alpha1", "8.6.0RC2", -1},
		{"8.6.0RC2", "8.6.0RC10", -1},
		{"8.6.0RC2", "8.6.0", -1},
		{"8.4", "8.4", 0},
	}
	for _, p := range pairs {
		if got := cmpVersion(p.a, p.b); got != p.want {
			t.Fatalf("cmp(%s,%s) = %d, quería %d", p.a, p.b, got, p.want)
		}
	}
}

func published(pkg, ver, platform string, build int, at time.Time) Published {
	return Published{Package: pkg, Version: ver, Platform: platform, Build: build, Line: minorOf(ver),
		Asset: Asset{Name: AssetName(pkg, ver, build, platform, "tar.gz"),
			BrowserDownloadURL: "https://example/" + AssetName(pkg, ver, build, platform, "tar.gz"),
			Digest:             "sha256:" + fmt.Sprintf("%064d", build), CreatedAt: at}}
}

func TestPlaceChannels(t *testing.T) {
	now := time.Now().UTC()
	baseline := now.Add(-30 * 24 * time.Hour)
	d := &Decisions{Baseline: baseline, Approved: map[string]Approval{}, Hold: map[string]string{}, Yanked: map[string]string{}}
	patch, beta := 48*time.Hour, 7*24*time.Hour

	builds := []Published{
		published("php", "8.4.1", "linux-x64", 1, baseline.Add(-time.Hour)),  // baseline
		published("php", "8.4.2", "linux-x64", 1, now.Add(-72*time.Hour)),    // patch → stable
		published("php", "8.4.3", "linux-x64", 1, now.Add(-24*time.Hour)),    // patch → beta
		published("node", "28.0.0", "linux-x64", 1, now.Add(-24*time.Hour)),  // new → experimental
		published("php", "8.6.0RC1", "linux-x64", 1, now.Add(-24*time.Hour)), // RC → beta
	}
	all := Place(builds, d, patch, beta, now)
	byKey := map[string]Placed{}
	for _, p := range all {
		byKey[p.key()] = p
	}
	cases := []struct {
		key   string
		level Level
		kind  string
	}{
		{"php-8.4.1-build1-linux-x64", Stable, "baseline"},
		{"php-8.4.2-build1-linux-x64", Stable, "patch"},
		{"php-8.4.3-build1-linux-x64", Beta, "patch"},
		{"node-28.0.0-build1-linux-x64", Experimental, "new"},
		{"php-8.6.0RC1-build1-linux-x64", Beta, "prerelease"},
	}
	for _, c := range cases {
		p, ok := byKey[c.key]
		if !ok {
			t.Fatalf("falta %s", c.key)
		}
		if p.Level != c.level || p.Kind != c.kind {
			t.Fatalf("%s: %s/%s, quería %s/%s (%s)", c.key, p.Kind, channelNames[p.Level], c.kind, channelNames[c.level], p.Why)
		}
	}
	if !byKey["node-28.0.0-build1-linux-x64"].NeedsDecision {
		t.Fatal("una línea nueva debe pedir decisión")
	}
}

func TestDecideRules(t *testing.T) {
	now := time.Now().UTC()
	d := &Decisions{Baseline: now.Add(-30 * 24 * time.Hour), Approved: map[string]Approval{}, Hold: map[string]string{}, Yanked: map[string]string{}}
	builds := []Published{
		published("node", "28.0.0", "linux-x64", 1, now.Add(-24*time.Hour)),
		published("php", "8.6.0RC1", "linux-x64", 1, now.Add(-24*time.Hour)),
	}
	all := Place(builds, d, 48*time.Hour, 7*24*time.Hour, now)

	if _, err := Decide(d, all, "promote-beta", "node-28.0.0", "", now); err != nil {
		t.Fatal(err)
	}
	if d.Approved["node-28.0.0-build1-linux-x64"].Beta == nil {
		t.Fatal("no se registró la aprobación a beta")
	}
	if _, err := Decide(d, all, "promote-stable", "php-8.6.0RC1", "", now); err == nil {
		t.Fatal("un RC no puede ir a stable")
	}
	if _, err := Decide(d, all, "yank", "node-28.0.0", "roto", now); err == nil {
		t.Fatal("yank sin número de build debe fallar")
	}
	if _, err := Decide(d, all, "yank", "node-28.0.0-build1-linux-x64", "roto", now); err != nil {
		t.Fatal(err)
	}
	if d.Yanked["node-28.0.0-build1-linux-x64"] != "roto" {
		t.Fatal("no se registró el yank")
	}
	if _, err := Decide(d, all, "hold", "node-28.0.0-build1", "", now); err == nil {
		t.Fatal("hold sin motivo debe fallar")
	}
}

func TestManifestSignVerify(t *testing.T) {
	dir := t.TempDir()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(dir, "manifest.pub")
	if err := os.WriteFile(pubPath, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	v := &Versions{}
	v.Channels.PatchHours, v.Channels.BetaAfterDays, v.Manifest.ExpiresDays = 48, 7, 30
	now := time.Now().UTC()
	d := &Decisions{Baseline: now.Add(-30 * 24 * time.Hour), Approved: map[string]Approval{}, Hold: map[string]string{}, Yanked: map[string]string{}}
	b := published("php", "8.4.1", "linux-x64", 1, now.Add(-31*24*time.Hour))
	all := Place([]Published{b}, d, v.PatchWait(), v.BetaWait(), now)
	m := ChannelManifest(all, Stable, now, v, map[string]string{b.Asset.Name: "abc"})
	if countEntries(m) != 1 {
		t.Fatalf("el manifiesto stable debería tener 1 entrada, tiene %d", countEntries(m))
	}
	data, _ := json.MarshalIndent(m, "", "  ")
	data = append(data, '\n')
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, data)) + "\n"
	mf, sf := filepath.Join(dir, "manifest.json"), filepath.Join(dir, "manifest.json.sig")
	if err := os.WriteFile(mf, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sf, []byte(sig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Verify(pubPath, mf, sf, "stable"); err != nil {
		t.Fatal(err)
	}
	if err := Verify(pubPath, mf, sf, "beta"); err == nil {
		t.Fatal("debió rechazar el canal beta")
	}
	data[10] ^= 0xff
	if err := os.WriteFile(mf, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Verify(pubPath, mf, sf, "stable"); err == nil {
		t.Fatal("debió rechazar la firma")
	}
}

func TestLatestPostGISUsesConfiguredURL(t *testing.T) {
	s, srv := testSource(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `<a href="postgis-3.4.3.tar.gz">postgis-3.4.3.tar.gz</a>`)
	}))
	_ = srv
	got, err := latestPostGIS(s, []string{"3.4"})
	if err != nil {
		t.Fatal(err)
	}
	if got["3.4"] != "3.4.3" {
		t.Fatalf("latestPostGIS: %+v", got)
	}
}

func TestPlanWithLocalSources(t *testing.T) {
	s, _ := testSource(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/repos/o/r/releases":
			fmt.Fprint(w, `[{"tag_name":"postgres-18.6","assets":[]}]`)
		case r.URL.Path == "/versions.json":
			fmt.Fprint(w, `[{"major":"18","latestMinor":"6"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	v := &Versions{}
	v.Channels.PatchHours, v.Channels.BetaAfterDays, v.Manifest.ExpiresDays = 48, 7, 30
	v.Packages = map[string]PkgConfig{
		"postgres": {Lines: []string{"18"}, Platforms: map[string]PlatformConfig{
			"linux-x64": {How: "build", Build: 1},
		}},
	}
	if err := v.Check(); err != nil {
		t.Fatal(err)
	}
	plan, err := MakePlan(s, v, PlanOptions{Repo: "o/r", Packages: "postgres"}, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Builds) != 1 || plan.Builds[0].Package != "postgres" || plan.Builds[0].Version != "18.6" {
		t.Fatalf("plan: %+v", plan.Builds)
	}
	var out bytes.Buffer
	if err := plan.WriteOutput(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"package":"postgres"`) || !strings.Contains(out.String(), "any=true") {
		t.Fatalf("salida: %s", out.String())
	}
}

func TestComposerPlan(t *testing.T) {
	s, _ := testSource(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/o/r/releases":
			// 2.8.5 ya publicado: el plan debe pedir solo el 2.8.6.
			fmt.Fprint(w, `[{"tag_name":"composer-2.8.5","assets":[{"name":"composer-2.8.5-build1-linux-x64.tar.gz"}]}]`)
		case "/repos/composer/composer/releases":
			fmt.Fprint(w, `[{"tag_name":"2.8.6","assets":[]},{"tag_name":"2.8.5","assets":[]}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	v := &Versions{}
	v.Channels.PatchHours, v.Channels.BetaAfterDays, v.Manifest.ExpiresDays = 48, 7, 30
	v.Packages = map[string]PkgConfig{
		"composer": {Lines: []string{"2"}, Platforms: map[string]PlatformConfig{
			"linux-x64": {How: "mirror", Build: 1},
		}},
	}
	if err := v.Check(); err != nil {
		t.Fatal(err)
	}
	plan, err := MakePlan(s, v, PlanOptions{Repo: "o/r", Packages: "composer"}, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Mirrors) != 1 || plan.Mirrors[0].Version != "2.8.6" {
		t.Fatalf("plan: %+v", plan.Mirrors)
	}
}

func TestPublishedBuildsIgnoresUnknownPackages(t *testing.T) {
	digest := "sha256:" + strings.Repeat("0", 64)
	releases := []Release{
		{TagName: "node-22.1.0", Assets: []Asset{
			{Name: AssetName("node", "22.1.0", 1, "linux-x64", "tar.gz"), Digest: digest},
		}},
		{TagName: "php-exts-8.3", Assets: []Asset{
			{Name: AssetName("php-exts", "8.3", 1, "windows-x64", "zip"), Digest: digest},
		}},
		{TagName: "postgres-pg16-16.2", Assets: []Asset{
			{Name: AssetName("postgres-pg16", "16.2", 1, "linux-x64", "tar.gz"), Digest: digest},
		}},
		{TagName: "laradumps-0.2.0", Assets: []Asset{
			{Name: AssetName("laradumps", "0.2.0", 1, "linux-x64", "tar.gz"), Digest: digest},
		}},
	}
	s, _ := testSource(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewEncoder(w).Encode(releases); err != nil {
			t.Error(err)
		}
	}))
	v := &Versions{Packages: map[string]PkgConfig{
		"node":     {Lines: []string{"22"}},
		"postgres": {Lines: []string{"16"}, Postgres: []string{"16"}},
	}}
	builds, err := publishedBuilds(s, v, "o/r")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, b := range builds {
		got[b.Package] = true
	}
	for _, pkg := range []string{"node", "php-exts", "postgres-pg16"} {
		if !got[pkg] {
			t.Errorf("falta %s en %+v", pkg, builds)
		}
	}
	if got["laradumps"] {
		t.Fatalf("laradumps no debería entrar en el manifiesto: %+v", builds)
	}
}

func TestCheckInformaLineaImparDeNode(t *testing.T) {
	s, _ := testSource(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/php.json":
			fmt.Fprint(w, `[]`)
		case "/pre-release-builds.php":
			fmt.Fprint(w, `{}`)
		case "/repos/crazywhalecc/static-php-cli/releases", "/repos/crazywhalecc/static-php-cli/tags":
			fmt.Fprint(w, `[]`)
		case "/nodejs.json":
			fmt.Fprint(w, `[{"cycle":"25","releaseDate":"2025-10-01","eol":"2027-04-01","lts":false}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	v := &Versions{Packages: map[string]PkgConfig{"node": {Lines: []string{"22", "24"}}}}

	findings, problems := Check(s, v, "", time.Now().UTC())
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	for _, f := range findings {
		if f.Title == "Nueva línea: Node.js 25" {
			return
		}
	}
	t.Fatalf("no se informó la línea impar 25: %+v", findings)
}
