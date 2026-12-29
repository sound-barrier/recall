package app

import (
	"os"
	"os/exec"
	"path/filepath"

	"recall/pkg/probe"
)

// ProbeTesseractBinary walks a per-OS candidate list looking for a
// working Tesseract install, then falls back to PATH lookup if none
// of the well-known locations resolved. Matches the ProbeScreenshotsDir
// shape so the frontend's Detect button can reuse the same chip / tried-
// list rendering.
//
// User report (Windows): the screenshots-folder probe found the OW
// folder, but the Tesseract binary required manual picking. The list
// covers per-user installer prefixes (AppData), package managers
// (Chocolatey, scoop, snap, MacPorts), and PATH so the same Detect
// gesture lands a working binary on more machines.
//
// Where the engine is bundled there is nothing to look for: Detect reports
// the bundled engine and whether it runs.
//
// Each candidate is filtered through checkTesseract — file-exists
// alone isn't enough since a forgotten 3.x install would otherwise
// "succeed" while producing wrong OCR output.
func (a *App) ProbeTesseractBinary() probe.Result {
	if tesseractBundled() {
		path := bundledTesseractPath()
		return probe.Result{Found: checkTesseract(path).Found, Path: path, Tried: []string{path}}
	}
	tried := tesseractProbeCandidates(hostGOOS, hostSearchRoots())

	for _, c := range tried {
		if _, err := os.Stat(c); err != nil {
			continue
		}
		if checkTesseract(c).Found {
			return probe.Result{Found: true, Path: c, Tried: tried}
		}
	}
	// PATH lookup as a last resort. Tracked separately in Tried so
	// the "looked in" disclosure differentiates well-known paths
	// from the bare command we asked the OS to resolve.
	if p, err := exec.LookPath(tesseractExecName()); err == nil {
		tried = append(tried, "PATH: "+p)
		if checkTesseract(p).Found {
			return probe.Result{Found: true, Path: p, Tried: tried}
		}
	}
	return probe.Result{Found: false, Tried: tried}
}

func tesseractExecName() string {
	if hostGOOS == "windows" {
		return "tesseract.exe"
	}
	return "tesseract"
}

// tesseractProbeCandidates returns the ordered candidate list for the
// given GOOS and search roots. Kept pure (no os.Stat, no env lookups) so
// tests can exercise the per-OS shape without touching the real home or
// exe directory.
func tesseractProbeCandidates(goos string, roots tesseractSearchRoots) []string {
	switch goos {
	case "darwin":
		return []string{
			"/opt/homebrew/bin/tesseract",
			"/usr/local/bin/tesseract",
			"/opt/local/bin/tesseract", // MacPorts
		}
	case "linux":
		return []string{
			"/usr/bin/tesseract",
			"/usr/local/bin/tesseract",
			"/snap/bin/tesseract",
			"/var/lib/flatpak/exports/bin/tesseract",
		}
	case "windows":
		var c []string
		if roots.exeDir != "" {
			// The installer's own copy, the build the parser is tested against.
			c = append(c, roots.exeDir+`\tesseract\tesseract.exe`)
		}
		c = append(c,
			`C:\Program Files\Tesseract-OCR\tesseract.exe`,
			`C:\Program Files (x86)\Tesseract-OCR\tesseract.exe`,
			`C:\ProgramData\chocolatey\bin\tesseract.exe`,
		)
		if home := roots.home; home != "" {
			// String concat with `\` rather than filepath.Join — on a
			// non-Windows host (Linux CI runner exercising the
			// "windows" branch) filepath.Join would use `/` and
			// produce mixed separators that never match a real install.
			c = append(
				c,
				home+`\AppData\Local\Programs\Tesseract-OCR\tesseract.exe`,
				home+`\scoop\shims\tesseract.exe`,
			)
		}
		return c
	}
	return nil
}

// tesseractSearchRoots are the per-machine directories the candidate list is
// built from: the user's home, and the directory Recall's own exe runs from.
type tesseractSearchRoots struct {
	home   string
	exeDir string
}

// hostSearchRoots reads both roots from this machine. Either is left empty
// when the OS cannot say, which drops the candidates built from it.
func hostSearchRoots() tesseractSearchRoots {
	home, _ := os.UserHomeDir()
	var exeDir string
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	return tesseractSearchRoots{home: home, exeDir: exeDir}
}
