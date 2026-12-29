package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"recall/pkg/app"
	"recall/pkg/db/dbtest"
)

// SetTesseractPath is the sink CodeQL flags for command injection: the value
// it accepts reaches exec.Command. What the rejection branch owes the caller is
// twofold — the previously working configuration must survive a bad submission,
// and the reason must land in the cached status so the Engine banner explains
// itself without a second round-trip.
func TestSetTesseractPath_RejectionPreservesConfigAndReportsWhy(t *testing.T) {
	const working = "/opt/homebrew/bin/tesseract"
	rejected := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"relative", "bin/tesseract"},
		{"non-canonical", "/usr/local/../bin/tesseract"},
		{"wrong basename", "/usr/bin/imagemagick"},
		{"shell metacharacters", "/usr/bin/tesseract; rm -rf /"},
	}
	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			a := tesseractApp(t, working)

			status, err := a.SetTesseractPath(tc.in)

			if !errors.Is(err, app.ErrInvalidTesseractPath) {
				t.Fatalf("err = %v, want ErrInvalidTesseractPath", err)
			}
			if got := app.SettingsOf(a).TesseractPath; got != working {
				t.Errorf("configured path became %q — a rejected submission clobbered a working setting", got)
			}
			if status.Error != err.Error() {
				t.Errorf("returned status.Error = %q, want the validation message %q", status.Error, err)
			}
			if cached := a.GetTesseractStatus().Error; cached != err.Error() {
				t.Errorf("cached status.Error = %q, want %q — the banner reads the cache", cached, err)
			}
		})
	}
}

func tesseractApp(t *testing.T, configured string) *app.App {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("RECALL_DATA_DIR", t.TempDir())
	a := app.NewWithStore(dbtest.New())
	app.SettingsOf(a).TesseractPath = configured
	return a
}

// On Windows Recall runs the Tesseract its installer ships beside the exe,
// the build its parser is tested against, and nothing else.
func bundledEnginePath(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(exe) + `\tesseract\tesseract.exe`
}

func TestTesseract_WindowsIgnoresASavedPathForTheBundledEngine(t *testing.T) {
	a := tesseractApp(t, "")
	app.SetHostGOOS(t, "linux")
	if _, err := a.SetTesseractPath("/usr/bin/tesseract"); err != nil {
		t.Fatalf("saving a path off Windows: %v", err)
	}

	app.SetHostGOOS(t, "windows")
	app.ResolveSettings(a)

	status := a.GetTesseractStatus()
	if want := bundledEnginePath(t); status.Path != want || !status.Bundled {
		t.Errorf("status = path %q bundled %v, want the bundled engine %q", status.Path, status.Bundled, want)
	}
}

func TestTesseract_WindowsRefusesToChangeTheEngine(t *testing.T) {
	a := tesseractApp(t, "")
	app.SetHostGOOS(t, "windows")
	app.ResolveSettings(a)
	want := bundledEnginePath(t)

	if _, err := a.SetTesseractPath(`C:\Program Files\Tesseract-OCR\tesseract.exe`); !errors.Is(err, app.ErrTesseractBundled) {
		t.Errorf("SetTesseractPath err = %v, want ErrTesseractBundled", err)
	}
	if got := a.GetTesseractStatus().Path; got != want {
		t.Errorf("after a refused set the engine is %q, want %q", got, want)
	}
	status, err := a.ResetTesseractPath()
	if err != nil || status.Path != want {
		t.Errorf("ResetTesseractPath = %q, %v; want the bundled engine", status.Path, err)
	}
	// There is nothing to install or point at: the fix is the installer.
	if !strings.Contains(status.Error, "Reinstall Recall") || strings.Contains(status.Error, "Settings → Engine") {
		t.Errorf("missing bundled engine reads %q, want it to say reinstall Recall", status.Error)
	}
	if found := a.ProbeTesseractBinary(); found.Path != want || !slices.Equal(found.Tried, []string{want}) {
		t.Errorf("Detect = %+v, want only the bundled engine", found)
	}
}

func TestTesseract_OffWindowsTheEngineIsTheUsersChoice(t *testing.T) {
	a := tesseractApp(t, "")
	app.SetHostGOOS(t, "linux")
	status, err := a.SetTesseractPath("/usr/bin/tesseract")
	if err != nil || status.Path != "/usr/bin/tesseract" || status.Bundled {
		t.Errorf("SetTesseractPath = path %q bundled %v err %v, want the user's path", status.Path, status.Bundled, err)
	}
}
