package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"devenv/internal/publisher"
)

// cmdRelease expone el lado productor del manifiesto: plan, manifest, decide, check, verify y keygen.
func cmdRelease(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("uso: devenv release plan|manifest|decide|check|verify|keygen [flags]")
	}
	sub, rest := args[0], args[1:]
	src := publisher.NewSource(os.Getenv("GITHUB_TOKEN"))

	switch sub {
	case "plan":
		fs := flag.NewFlagSet("release plan", flag.ExitOnError)
		versions := fs.String("versions", "versions.json", "archivo de versiones")
		repo := fs.String("repo", os.Getenv("GITHUB_REPOSITORY"), "owner/name del repositorio")
		onlyPHP := fs.String("php", "", "versiones de PHP a planificar (separadas por coma)")
		packages := fs.String("packages", "", "paquetes a planificar (separados por coma)")
		out := fs.String("out", "", "archivo donde añadir la salida (por defecto $GITHUB_OUTPUT)")
		fs.Parse(rest)
		v, err := publisher.LoadVersions(*versions)
		if err != nil {
			return err
		}
		plan, err := publisher.MakePlan(src, v, publisher.PlanOptions{Repo: *repo, PHPVersions: *onlyPHP, Packages: *packages}, os.Stderr)
		if err != nil {
			return err
		}
		if err := plan.WriteOutput(os.Stdout); err != nil {
			return err
		}
		path := *out
		if path == "" {
			path = os.Getenv("GITHUB_OUTPUT")
		}
		if path != "" {
			f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
			if err != nil {
				return err
			}
			defer f.Close()
			return plan.WriteOutput(f)
		}
		return nil

	case "manifest":
		fs := flag.NewFlagSet("release manifest", flag.ExitOnError)
		versions := fs.String("versions", "versions.json", "archivo de versiones")
		channels := fs.String("channels", "channels.json", "decisiones de canal")
		repo := fs.String("repo", os.Getenv("GITHUB_REPOSITORY"), "owner/name del repositorio")
		outDir := fs.String("out", ".", "directorio de los manifiestos y firmas")
		status := fs.String("status", "", "informe 'Listo para probar' (y <archivo>.waiting)")
		dryRun := fs.Bool("dry-run", false, "imprimir el canal de cada build sin escribir")
		fs.Parse(rest)
		v, err := publisher.LoadVersions(*versions)
		if err != nil {
			return err
		}
		d, err := publisher.LoadDecisions(*channels)
		if err != nil {
			return err
		}
		return publisher.Generate(src, v, d, publisher.ManifestOptions{
			VersionsPath: *versions, ChannelsPath: *channels, Repo: *repo,
			OutDir: *outDir, StatusPath: *status, DryRun: *dryRun,
		}, nil, os.Stdout, os.Stderr)

	case "decide":
		fs := flag.NewFlagSet("release decide", flag.ExitOnError)
		versions := fs.String("versions", "versions.json", "archivo de versiones")
		channels := fs.String("channels", "channels.json", "decisiones a actualizar")
		repo := fs.String("repo", os.Getenv("GITHUB_REPOSITORY"), "owner/name del repositorio")
		action := fs.String("action", "", "promote-beta, promote-stable, hold, unhold, yank o unyank")
		target := fs.String("target", "", "objetivo de la decisión")
		reason := fs.String("reason", "", "motivo (obligatorio en hold e yank)")
		fs.Parse(rest)
		v, err := publisher.LoadVersions(*versions)
		if err != nil {
			return err
		}
		d, err := publisher.LoadDecisions(*channels)
		if err != nil {
			return err
		}
		builds, err := publisher.PublishedFor(src, v, *repo)
		if err != nil {
			return err
		}
		now := time.Now().UTC().Truncate(time.Second)
		all := publisher.Place(builds, d, v.PatchWait(), v.BetaWait(), now)
		changes, err := publisher.Decide(d, all, strings.TrimSpace(*action), strings.TrimSpace(*target), strings.TrimSpace(*reason), now)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(d, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(*channels, append(data, '\n'), 0o644); err != nil {
			return err
		}
		for _, c := range changes {
			fmt.Println(c)
		}
		return nil

	case "check":
		fs := flag.NewFlagSet("release check", flag.ExitOnError)
		versions := fs.String("versions", "versions.json", "archivo de versiones")
		phpBuild := fs.String("php-build", "packages/php/macos/build.sh", "script de build de PHP macOS")
		out := fs.String("out", "findings.json", "archivo de hallazgos")
		fs.Parse(rest)
		v, err := publisher.LoadVersions(*versions)
		if err != nil {
			return err
		}
		script, err := os.ReadFile(*phpBuild)
		if err != nil {
			return err
		}
		findings, problems := publisher.Check(src, v, string(script), time.Now().UTC())
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "::warning::%s\n", p)
		}
		for _, f := range findings {
			fmt.Fprintf(os.Stderr, "%-5s %s\n", f.Kind, f.Title)
		}
		data, err := json.MarshalIndent(findings, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(*out, append(data, '\n'), 0o644)

	case "verify":
		fs := flag.NewFlagSet("release verify", flag.ExitOnError)
		pub := fs.String("pub", "manifest.pub", "clave pública en base64")
		channel := fs.String("channel", "", "canal exigido (stable, beta, experimental)")
		fs.Parse(rest)
		if fs.NArg() != 2 {
			return fmt.Errorf("uso: devenv release verify -pub manifest.pub [-channel stable] <manifiesto> <firma>")
		}
		return publisher.Verify(*pub, fs.Arg(0), fs.Arg(1), *channel)

	case "keygen":
		fs := flag.NewFlagSet("release keygen", flag.ExitOnError)
		pub := fs.String("pub", "manifest.pub", "archivo para la clave pública")
		fs.Parse(rest)
		return publisher.Keygen(*pub, os.Stdout)

	default:
		return fmt.Errorf("subcomando desconocido %q (plan, manifest, decide, check, verify, keygen)", sub)
	}
}
