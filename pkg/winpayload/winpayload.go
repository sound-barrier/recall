// Package winpayload reads third_party/tesseract/packages.yaml, the exact
// MSYS2 packages whose files make up the Tesseract that Recall's Windows
// installer bundles, and fetches them. cmd/fetch-tesseract stages the files
// for the installer; cmd/third-party-notices lists each package with its
// license texts and a link to its source.
package winpayload

import (
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// ErrInvalidManifest means packages.yaml is missing something a package needs
// to be fetched, verified or listed.
var ErrInvalidManifest = errors.New("invalid Tesseract package manifest")

// Package is one pinned MSYS2 package. File and Source are names under the
// manifest's Repository and Sources. Ship lists the archive members the
// installer carries; LicenseFiles are the reviewed copies of its license
// texts, relative to the repository root.
type Package struct {
	Name         string   `yaml:"name"`
	Version      string   `yaml:"version"`
	File         string   `yaml:"file"`
	SHA256       string   `yaml:"sha256"`
	Source       string   `yaml:"source"`
	License      string   `yaml:"license"`
	Why          string   `yaml:"why"`
	Ship         []string `yaml:"ship"`
	LicenseFiles []string `yaml:"license_files"`
}

// Manifest is packages.yaml.
type Manifest struct {
	Repository string    `yaml:"repository"`
	Sources    string    `yaml:"sources"`
	Packages   []Package `yaml:"packages"`
}

// PackageURL is where p's binary package is downloaded from.
func (m Manifest) PackageURL(p Package) string {
	return strings.TrimSuffix(m.Repository, "/") + "/" + p.File
}

// SourceURL is where p's complete corresponding source is published.
func (m Manifest) SourceURL(p Package) string {
	return strings.TrimSuffix(m.Sources, "/") + "/" + p.Source
}

// Parse decodes and validates packages.yaml.
func Parse(data []byte) (Manifest, error) {
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("%w: %w", ErrInvalidManifest, err)
	}
	if m.Repository == "" || m.Sources == "" || len(m.Packages) == 0 {
		return m, fmt.Errorf("%w: repository, sources and packages are all required", ErrInvalidManifest)
	}
	seen := map[string]bool{}
	for _, p := range m.Packages {
		if seen[p.Name] {
			return m, fmt.Errorf("%w: %s is listed twice", ErrInvalidManifest, p.Name)
		}
		seen[p.Name] = true
		if err := validate(p); err != nil {
			return m, fmt.Errorf("%w: %s: %w", ErrInvalidManifest, p.Name, err)
		}
	}
	return m, nil
}

func validate(p Package) error {
	if slices.Contains([]string{p.Name, p.Version, p.File, p.Source, p.License}, "") {
		return errors.New("name, version, file, source and license are all required")
	}
	if sum, err := hex.DecodeString(p.SHA256); err != nil || len(sum) != 32 {
		return fmt.Errorf("sha256 %q is not a SHA-256 in hex", p.SHA256)
	}
	if len(p.Ship) == 0 || len(p.LicenseFiles) == 0 {
		return errors.New("ship and license_files must each list at least one file")
	}
	return validateShip(p.Ship)
}

func validateShip(members []string) error {
	for _, member := range members {
		if _, err := InstallPath(member); err != nil {
			return err
		}
	}
	return nil
}

// installDirs maps the MSYS2 directories the payload takes files from to
// where they go beside tesseract.exe: DLLs next to the exe, which is where
// Windows looks for them first, and the model in tessdata\, where
// tesseract.exe looks when its built-in data path does not exist.
var installDirs = map[string]string{
	"ucrt64/bin":            "",
	"ucrt64/share/tessdata": "tessdata",
}

// InstallPath is where the archive member ship goes in the staged payload,
// as a slash-separated path relative to the payload's root.
func InstallPath(ship string) (string, error) {
	if path.Clean(ship) != ship {
		return "", fmt.Errorf("ship %q is not a clean path", ship)
	}
	dest, ok := installDirs[path.Dir(ship)]
	if !ok {
		return "", fmt.Errorf("ship %q is outside %v", ship, installDirNames())
	}
	return path.Join(dest, path.Base(ship)), nil
}

func installDirNames() []string {
	names := make([]string, 0, len(installDirs))
	for dir := range installDirs {
		names = append(names, dir)
	}
	return names
}
