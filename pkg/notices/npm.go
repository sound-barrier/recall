package notices

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type packageJSON struct {
	Dependencies map[string]string `json:"dependencies"`
}

type lockEntry struct {
	Version              string                             `json:"version"`
	License              string                             `json:"license"`
	Dev                  bool                               `json:"dev"`
	Dependencies         map[string]string                  `json:"dependencies"`
	PeerDependencies     map[string]string                  `json:"peerDependencies"`
	PeerDependenciesMeta map[string]struct{ Optional bool } `json:"peerDependenciesMeta"`
}

type packageLock struct {
	Packages map[string]lockEntry `json:"packages"`
}

// collectNPM walks the packages the frontend's runtime dependencies pull in,
// resolving each name the way npm does, from the requiring package's own
// node_modules outward to the root. devDependencies never ship.
func collectNPM(src Sources) ([]Component, error) {
	lock, roots, err := readNPMProject(src.NPMRoot)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var comps []Component
	queue := resolveAll(lock, "", roots)
	for len(queue) > 0 {
		key := queue[0]
		queue = queue[1:]
		if seen[key] {
			continue
		}
		seen[key] = true
		entry := lock.Packages[key]
		c, err := npmComponent(key, entry, src)
		if err != nil {
			return nil, err
		}
		comps = append(comps, c)
		queue = append(queue, resolveAll(lock, key, requiredBy(entry))...)
	}
	return comps, nil
}

func readNPMProject(root string) (packageLock, []string, error) {
	var manifest packageJSON
	if err := readJSON(filepath.Join(root, "package.json"), &manifest); err != nil {
		return packageLock{}, nil, err
	}
	var lock packageLock
	if err := readJSON(filepath.Join(root, "package-lock.json"), &lock); err != nil {
		return packageLock{}, nil, err
	}
	roots := make([]string, 0, len(manifest.Dependencies))
	for name := range manifest.Dependencies {
		roots = append(roots, name)
	}
	return lock, roots, nil
}

func readJSON(file string, into any) error {
	body, err := os.ReadFile(file) //nolint:gosec // the frontend's own manifest and lockfile
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, into); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	return nil
}

// requiredBy lists what a package needs installed beside it: its
// dependencies and its non-optional peers.
func requiredBy(entry lockEntry) []string {
	names := make([]string, 0, len(entry.Dependencies)+len(entry.PeerDependencies))
	for name := range entry.Dependencies {
		names = append(names, name)
	}
	for name := range entry.PeerDependencies {
		if !entry.PeerDependenciesMeta[name].Optional {
			names = append(names, name)
		}
	}
	return names
}

// resolveAll maps each name to the lockfile key npm loads it from when the
// package at key requires it. A name with no installed copy (an optional
// dependency for another platform) is skipped.
func resolveAll(lock packageLock, from string, names []string) []string {
	keys := make([]string, 0, len(names))
	for _, name := range names {
		if key, ok := resolve(lock, from, name); ok {
			keys = append(keys, key)
		}
	}
	return keys
}

func resolve(lock packageLock, from, name string) (string, bool) {
	for dir := from; ; dir = parentPackage(dir) {
		key := path.Join(dir, "node_modules", name)
		if entry, ok := lock.Packages[key]; ok && !entry.Dev {
			return key, true
		}
		if dir == "" {
			return "", false
		}
	}
}

// parentPackage strips the last node_modules/<name> from a lockfile key,
// keeping a scoped name whole.
func parentPackage(key string) string {
	i := strings.LastIndex(key, "node_modules/")
	if i <= 0 {
		return ""
	}
	return strings.TrimSuffix(key[:i], "/")
}

func npmComponent(key string, entry lockEntry, src Sources) (Component, error) {
	name := key[strings.LastIndex(key, "node_modules/")+len("node_modules/"):]
	override, ok := src.Manifest.Overrides["npm:"+name+"@"+entry.Version]
	if !ok {
		override = src.Manifest.Overrides["npm:"+name]
	}
	dir := filepath.Join(src.NPMRoot, filepath.FromSlash(key))
	if _, err := os.Stat(dir); err != nil {
		dir = ""
	}
	texts, err := readTexts(dir, override.Files, src.RepoRoot)
	if err != nil {
		return Component{}, fmt.Errorf("npm %s %s: %w", name, entry.Version, err)
	}
	license := entry.License
	if override.License != "" {
		license = override.License
	}
	if license == "" {
		return Component{}, fmt.Errorf("npm %s %s: %w", name, entry.Version, ErrUnclassified)
	}
	return Component{Name: name, Version: entry.Version, Ecosystem: EcosystemNPM, License: license, Texts: texts}, nil
}

// bundledFromNPM describes b from the npm package it names, installed at the
// root of the frontend's node_modules.
func bundledFromNPM(b Bundled, src Sources) (Component, error) {
	lock, _, err := readNPMProject(src.NPMRoot)
	if err != nil {
		return Component{}, err
	}
	key := path.Join("node_modules", b.NPMPackage)
	entry, ok := lock.Packages[key]
	if !ok {
		return Component{}, fmt.Errorf("bundled %s: npm package %s is not installed", b.Name, b.NPMPackage)
	}
	c, err := npmComponent(key, entry, src)
	if err != nil {
		return Component{}, err
	}
	c.Name, c.Ecosystem = b.Name, EcosystemBundled
	return c, nil
}
