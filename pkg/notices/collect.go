package notices

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// GoModule is one module compiled into the shipped binary, as go list
// reports it.
type GoModule struct {
	Path    string
	Version string
	Dir     string
}

// GoToolchain is the Go release the binary is built with; its standard
// library and runtime are compiled in as well.
type GoToolchain struct {
	Version string
	Root    string
}

// Override declares what the generator cannot read off a component itself:
// its license, for a text that is dual-licensed or unrecognized, or extra
// license files, for a package that ships none. Files are relative to the
// repository root. Why is for the reviewer and is required.
type Override struct {
	License string   `yaml:"license"`
	Files   []string `yaml:"files"`
	Why     string   `yaml:"why"`
}

// Bundled is a component Recall ships that is neither a Go module nor an
// npm runtime package. Files are relative to the repository root. Naming
// NPMPackage instead takes the version, license and files from that package
// in the frontend's lockfile: for code a devDependency copies into the
// bundle, such as a code generator's runtime.
type Bundled struct {
	Name       string   `yaml:"name"`
	Version    string   `yaml:"version"`
	License    string   `yaml:"license"`
	Files      []string `yaml:"files"`
	NPMPackage string   `yaml:"npm_package"`
	// Source links the complete corresponding source of this exact version.
	// A copyleft component cannot ship without one.
	Source string `yaml:"source"`
}

// Manifest is the reviewed input that completes what the generator reads:
// overrides keyed "go:<module path>", "npm:<package name>" or, for one
// installed copy only, "npm:<package name>@<version>"; and bundled components.
type Manifest struct {
	Overrides map[string]Override `yaml:"overrides"`
	Bundled   []Bundled           `yaml:"bundled"`
}

// Sources is everything Collect reads.
type Sources struct {
	GoModules   []GoModule
	GoToolchain GoToolchain
	// NPMRoot holds package.json, package-lock.json and node_modules.
	NPMRoot  string
	RepoRoot string
	Manifest Manifest
}

// Collect lists every component, sorted by ecosystem, name and version. It
// fails on any component whose license it cannot name, that has no text to
// ship, or whose license is not on the allowlist.
func Collect(src Sources) ([]Component, error) {
	comps, err := collectGo(src)
	if err != nil {
		return nil, err
	}
	npm, err := collectNPM(src)
	if err != nil {
		return nil, err
	}
	bundled, err := collectBundled(src)
	if err != nil {
		return nil, err
	}
	comps = append(append(comps, npm...), bundled...)
	for _, c := range comps {
		if err := checkAllowed(c); err != nil {
			return nil, fmt.Errorf("%s %s %s: %w", c.Ecosystem, c.Name, c.Version, err)
		}
	}
	slices.SortFunc(comps, compareComponents)
	return comps, nil
}

func compareComponents(a, b Component) int {
	return cmp.Or(cmp.Compare(a.Ecosystem, b.Ecosystem), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
}

func collectGo(src Sources) ([]Component, error) {
	std, err := readTexts(src.GoToolchain.Root, nil, src.RepoRoot)
	if err != nil {
		return nil, fmt.Errorf("go standard library: %w", err)
	}
	comps := []Component{{
		Name: "Go standard library", Version: src.GoToolchain.Version,
		Ecosystem: EcosystemGo, License: "BSD-3-Clause", Texts: std,
	}}
	for _, m := range src.GoModules {
		c, err := goComponent(m, src)
		if err != nil {
			return nil, fmt.Errorf("go %s %s: %w", m.Path, m.Version, err)
		}
		comps = append(comps, c)
	}
	return comps, nil
}

func goComponent(m GoModule, src Sources) (Component, error) {
	override := src.Manifest.Overrides["go:"+m.Path]
	texts, err := readTexts(m.Dir, override.Files, src.RepoRoot)
	if err != nil {
		return Component{}, err
	}
	license := override.License
	if license == "" {
		if license, err = classify(texts[0].Body); err != nil {
			return Component{}, err
		}
	}
	return Component{Name: m.Path, Version: m.Version, Ecosystem: EcosystemGo, License: license, Texts: texts}, nil
}

func collectBundled(src Sources) ([]Component, error) {
	comps := make([]Component, 0, len(src.Manifest.Bundled))
	for _, b := range src.Manifest.Bundled {
		if b.NPMPackage != "" {
			c, err := bundledFromNPM(b, src)
			if err != nil {
				return nil, err
			}
			comps = append(comps, c)
			continue
		}
		texts, err := readTexts("", b.Files, src.RepoRoot)
		if err != nil {
			return nil, fmt.Errorf("bundled %s: %w", b.Name, err)
		}
		comps = append(comps, Component{Name: b.Name, Version: b.Version, Ecosystem: EcosystemBundled, License: b.License, Texts: texts, Source: b.Source})
	}
	return comps, nil
}

// licenseFileName matches the files a license tells a distributor to keep:
// LICENSE in either spelling, COPYING, NOTICE and UNLICENSE, with any suffix.
var licenseFileName = regexp.MustCompile(`(?i)^(licen[cs]e|copying|notice|unlicense)([.\-_].*)?$`)

// readTexts reads the license files at the root of dir (none when dir is
// empty), then the extra files, which are relative to repoRoot. The primary
// license comes first: the classifier reads Texts[0].
func readTexts(dir string, extra []string, repoRoot string) ([]Text, error) {
	paths, err := licenseFilesIn(dir)
	if err != nil {
		return nil, err
	}
	for _, rel := range extra {
		paths = append(paths, filepath.Join(repoRoot, filepath.FromSlash(rel)))
	}
	if len(paths) == 0 {
		return nil, ErrNoLicenseText
	}
	texts := make([]Text, 0, len(paths))
	for _, p := range paths {
		body, err := os.ReadFile(p) //nolint:gosec // paths come from the module cache, node_modules and the reviewed manifest
		if err != nil {
			return nil, err
		}
		texts = append(texts, Text{File: filepath.Base(p), Body: strings.ReplaceAll(string(body), "\r\n", "\n")})
	}
	return texts, nil
}

func licenseFilesIn(dir string) ([]string, error) {
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if !e.IsDir() && licenseFileName.MatchString(e.Name()) {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	slices.SortFunc(paths, comparePrimaryFirst)
	return paths, nil
}

// comparePrimaryFirst orders NOTICE and other side files after the license
// itself, and otherwise by name.
func comparePrimaryFirst(a, b string) int {
	return cmp.Or(cmp.Compare(isSideFile(a), isSideFile(b)), cmp.Compare(filepath.Base(a), filepath.Base(b)))
}

func isSideFile(path string) int {
	if strings.HasPrefix(strings.ToUpper(filepath.Base(path)), "NOTICE") {
		return 1
	}
	return 0
}
