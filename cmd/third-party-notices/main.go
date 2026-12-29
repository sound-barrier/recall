// Command third-party-notices writes the license notices for every
// third-party component Recall ships into pkg/notices/generated/:
// third_party_notices.json, which the app embeds and shows under About →
// Open-source licenses, and THIRD_PARTY_NOTICES.txt, which the installer puts
// beside the exe. Builds that ship or test the app run it first; the files
// are not committed, so a dependency bump needs no regeneration.
//
// Usage, from the repository root:
//
//	third-party-notices          write both files
//	third-party-notices -check   only check that every component can ship
//
// Either way it fails on a component whose license it cannot name, that has
// no license text, or whose license is not on the allowlist.
//
// The Go modules are the ones compiled into the Windows release build
// (GOOS=windows, CGO_ENABLED=0, default tags), which is the only binary
// Recall ships. The npm packages are the frontend's runtime dependency tree
// as frontend/node_modules holds it, so run npm ci first. Anything the
// generator cannot read off a component is declared in
// third_party/notices.yaml. The Tesseract the installer bundles is read from
// third_party/tesseract/packages.yaml, one component per pinned package, each
// with a link to its exact source.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"recall/pkg/notices"
	"recall/pkg/winpayload"
)

const (
	manifestFile  = "third_party/notices.yaml"
	tesseractFile = "third_party/tesseract/packages.yaml"
)

var outputDir = filepath.Join("pkg", "notices", notices.GeneratedDir)

func main() {
	check := flag.Bool("check", false, "only check that every component can ship; write nothing")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, "third-party-notices:", err)
		os.Exit(1)
	}
}

func run(check bool) error {
	src, err := gatherSources()
	if err != nil {
		return err
	}
	comps, err := notices.Collect(src)
	if err != nil || check {
		return err
	}
	data, err := json.Marshal(comps)
	if err != nil {
		return err
	}
	return writeOutputs(map[string][]byte{
		notices.JSONFile: data,
		notices.TextFile: []byte(notices.RenderText(comps)),
	})
}

func gatherSources() (notices.Sources, error) {
	modules, err := shippedGoModules()
	if err != nil {
		return notices.Sources{}, err
	}
	toolchain, err := goToolchain()
	if err != nil {
		return notices.Sources{}, err
	}
	manifest, err := readManifest()
	if err != nil {
		return notices.Sources{}, err
	}
	tesseract, err := tesseractPackages()
	if err != nil {
		return notices.Sources{}, err
	}
	manifest.Bundled = append(manifest.Bundled, tesseract...)
	return notices.Sources{
		GoModules: modules, GoToolchain: toolchain,
		NPMRoot: "frontend", RepoRoot: ".", Manifest: manifest,
	}, nil
}

// releaseBuildEnv is the environment of the Windows release build.
var releaseBuildEnv = []string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"}

func goCommand(args ...string) (string, error) {
	cmd := exec.CommandContext(context.Background(), "go", args...) //nolint:gosec // every caller passes fixed go subcommands from this file
	cmd.Env = append(os.Environ(), releaseBuildEnv...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go %s: %w: %s", strings.Join(args, " "), err, stderr.String())
	}
	return string(out), nil
}

func shippedGoModules() ([]notices.GoModule, error) {
	const format = `{{with .Module}}{{if not .Main}}{{.Path}}	{{.Version}}	{{with .Replace}}{{.Dir}}{{else}}{{.Dir}}{{end}}{{end}}{{end}}`
	// -e: the dependency graph does not depend on embedded files, and the
	// notices are generated before the frontend build fills frontend/dist,
	// whose //go:embed would otherwise fail the listing.
	out, err := goCommand("list", "-e", "-deps", "-f", format, ".")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var modules []notices.GoModule
	for line := range strings.SplitSeq(out, "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || seen[fields[0]] {
			continue
		}
		seen[fields[0]] = true
		modules = append(modules, notices.GoModule{Path: fields[0], Version: fields[1], Dir: fields[2]})
	}
	return modules, nil
}

func goToolchain() (notices.GoToolchain, error) {
	out, err := goCommand("env", "GOVERSION", "GOROOT")
	if err != nil {
		return notices.GoToolchain{}, err
	}
	lines := strings.Fields(out)
	if len(lines) != 2 {
		return notices.GoToolchain{}, fmt.Errorf("go env GOVERSION GOROOT printed %q", out)
	}
	return notices.GoToolchain{Version: lines[0], Root: lines[1]}, nil
}

func readManifest() (notices.Manifest, error) {
	var m notices.Manifest
	body, err := os.ReadFile(manifestFile)
	if err != nil {
		return m, err
	}
	if err := yaml.Unmarshal(body, &m); err != nil {
		return m, fmt.Errorf("%s: %w", manifestFile, err)
	}
	for key, o := range m.Overrides {
		if strings.TrimSpace(o.Why) == "" {
			return m, fmt.Errorf("%s: override %s gives no why", manifestFile, key)
		}
	}
	return m, nil
}

func tesseractPackages() ([]notices.Bundled, error) {
	body, err := os.ReadFile(tesseractFile)
	if err != nil {
		return nil, err
	}
	m, err := winpayload.Parse(body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tesseractFile, err)
	}
	bundled := make([]notices.Bundled, 0, len(m.Packages))
	for _, p := range m.Packages {
		bundled = append(bundled, notices.Bundled{
			Name: p.Name, Version: p.Version, License: p.License,
			Files: p.LicenseFiles, Source: m.SourceURL(p),
		})
	}
	return bundled, nil
}

func writeOutputs(outputs map[string][]byte) error {
	for name, data := range outputs {
		if err := os.WriteFile(filepath.Join(outputDir, name), data, 0o644); err != nil { //nolint:gosec // build inputs, world-readable like the source tree
			return err
		}
	}
	return nil
}
