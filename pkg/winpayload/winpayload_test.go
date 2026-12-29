package winpayload_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"recall/pkg/winpayload"
)

const validManifest = `
repository: https://repo.example/ucrt64/
sources: https://repo.example/sources/
packages:
  - name: zlib
    version: "1.3.1-1"
    file: zlib-1.3.1-1-any.pkg.tar.zst
    sha256: %s
    source: zlib-1.3.1-1.src.tar.zst
    license: Zlib
    ship:
      - ucrt64/bin/zlib1.dll
      - ucrt64/share/tessdata/eng.traineddata
    license_files:
      - third_party/licenses/zlib/LICENSE
`

func manifestYAML(sha string) []byte {
	return []byte(strings.Replace(validManifest, "%s", sha, 1))
}

func TestParse_ReadsPackagesAndBuildsTheirURLs(t *testing.T) {
	m, err := winpayload.Parse(manifestYAML(strings.Repeat("a", 64)))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Packages) != 1 {
		t.Fatalf("packages = %d, want 1", len(m.Packages))
	}
	p := m.Packages[0]
	if got := m.PackageURL(p); got != "https://repo.example/ucrt64/zlib-1.3.1-1-any.pkg.tar.zst" {
		t.Errorf("PackageURL = %q", got)
	}
	if got := m.SourceURL(p); got != "https://repo.example/sources/zlib-1.3.1-1.src.tar.zst" {
		t.Errorf("SourceURL = %q", got)
	}
}

func TestParse_RefusesAnIncompletePackage(t *testing.T) {
	cases := map[string]string{
		"short hash":       strings.Repeat("a", 63),
		"non-hex hash":     strings.Repeat("g", 64),
		"no license files": strings.Repeat("a", 64) + "\n    license_files: []",
	}
	for name, sha := range cases {
		t.Run(name, func(t *testing.T) {
			body := manifestYAML(sha)
			if name == "no license files" {
				body = []byte(strings.Replace(string(manifestYAML(strings.Repeat("a", 64))),
					"    license_files:\n      - third_party/licenses/zlib/LICENSE\n", "", 1))
			}
			if _, err := winpayload.Parse(body); !errors.Is(err, winpayload.ErrInvalidManifest) {
				t.Errorf("Parse err = %v, want ErrInvalidManifest", err)
			}
		})
	}
}

func TestParse_RefusesAFileItCannotPlace(t *testing.T) {
	body := strings.Replace(string(manifestYAML(strings.Repeat("a", 64))),
		"ucrt64/bin/zlib1.dll", "ucrt64/lib/libz.a", 1)
	if _, err := winpayload.Parse([]byte(body)); !errors.Is(err, winpayload.ErrInvalidManifest) {
		t.Errorf("Parse err = %v, want ErrInvalidManifest", err)
	}
}

func TestInstallPath_FlattensBinAndKeepsTessdata(t *testing.T) {
	cases := map[string]string{
		"ucrt64/bin/tesseract.exe":              "tesseract.exe",
		"ucrt64/share/tessdata/eng.traineddata": "tessdata/eng.traineddata",
	}
	for ship, want := range cases {
		got, err := winpayload.InstallPath(ship)
		if err != nil || got != want {
			t.Errorf("InstallPath(%q) = %q, %v; want %q", ship, got, err, want)
		}
	}
	if _, err := winpayload.InstallPath("ucrt64/bin/../../etc/passwd"); err == nil {
		t.Error("InstallPath accepted a path that climbs out of its directory")
	}
}

func servePackage(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	body, err := os.ReadFile("testdata/zlib-1.3.1-1-any.pkg.tar.zst")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ucrt64/zlib-1.3.1-1-any.pkg.tar.zst" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv, hex.EncodeToString(sum[:])
}

func pointAt(t *testing.T, srv *httptest.Server, sha string) winpayload.Manifest {
	t.Helper()
	m, err := winpayload.Parse(manifestYAML(sha))
	if err != nil {
		t.Fatal(err)
	}
	m.Repository = srv.URL + "/ucrt64/"
	return m
}

func TestFetch_WritesOnlyTheShippedFiles(t *testing.T) {
	srv, sha := servePackage(t)
	out := t.TempDir()
	err := winpayload.Fetch(context.Background(), srv.Client(), pointAt(t, srv, sha), t.TempDir(), out)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	for rel, want := range map[string]string{"zlib1.dll": "dll\n", "tessdata/eng.traineddata": "model\n"} {
		got, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", rel, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "libz.a")); !os.IsNotExist(err) {
		t.Errorf("a file the manifest does not ship was written (stat err %v)", err)
	}
}

func TestFetch_RefusesAPackageWhoseHashDiffers(t *testing.T) {
	srv, _ := servePackage(t)
	out := t.TempDir()
	err := winpayload.Fetch(context.Background(), srv.Client(), pointAt(t, srv, strings.Repeat("0", 64)), t.TempDir(), out)
	if !errors.Is(err, winpayload.ErrChecksum) {
		t.Fatalf("Fetch err = %v, want ErrChecksum", err)
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Errorf("Fetch wrote %d entries from an unverified package", len(entries))
	}
}
