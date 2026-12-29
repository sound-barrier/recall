// Package notices holds the license notices for every third-party component
// Recall ships: the Go modules compiled into the Windows exe, the Go standard
// library, the npm packages bundled into the frontend, and anything bundled
// beside them.
//
// cmd/third-party-notices collects the list from the module cache and
// frontend/node_modules at build time and writes it into generated/, which
// this package embeds. The release build, the e2e build and the server build
// generate it; a plain development build carries none, and Load says so.
package notices

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sync"
)

// Component is one third-party work and the texts its license requires to
// travel with it.
type Component struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Ecosystem string `json:"ecosystem"`
	// License is an SPDX expression such as "MIT" or "MIT AND Apache-2.0".
	License string `json:"license"`
	Texts   []Text `json:"texts"`
	// Source links the complete corresponding source of this exact version.
	// Every copyleft component has one; see SourceOffer.
	Source string `json:"source,omitempty"`
}

// Text is one license, notice or copying file, verbatim.
type Text struct {
	File string `json:"file"`
	Body string `json:"body"`
}

// The ecosystems a component can come from.
const (
	EcosystemGo      = "go"
	EcosystemNPM     = "npm"
	EcosystemBundled = "bundled"
)

// The files cmd/third-party-notices writes into GeneratedDir.
const (
	GeneratedDir  = "generated"
	JSONFile      = "third_party_notices.json"
	TextFile      = "THIRD_PARTY_NOTICES.txt"
	generatedJSON = GeneratedDir + "/" + JSONFile
)

//go:embed all:generated
var generated embed.FS

var loadEmbedded = sync.OnceValues(func() (List, error) {
	data, err := fs.ReadFile(generated, generatedJSON)
	if errors.Is(err, fs.ErrNotExist) {
		return List{}, nil
	}
	if err != nil {
		return List{}, err
	}
	return Parse(data)
})

// List is the notices a build carries. Included is false for a build made
// without generating them, which is a development build, never a release.
type List struct {
	Included   bool
	Components []Component
}

// Load returns the notices this build embeds.
func Load() (List, error) {
	return loadEmbedded()
}

// Parse decodes the JSON cmd/third-party-notices writes.
func Parse(data []byte) (List, error) {
	var comps []Component
	if err := json.Unmarshal(data, &comps); err != nil {
		return List{}, fmt.Errorf("decode %s: %w", JSONFile, err)
	}
	return List{Included: true, Components: comps}, nil
}
