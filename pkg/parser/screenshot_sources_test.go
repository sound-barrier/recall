package parser_test

import (
	"testing"

	"recall/pkg/parser"
)

// TestScreenshotSourcesYAML_LoadsCleanly is the build-time gate
// against a broken screenshot_sources.yaml shipping. init() has
// already run by test binary start, so LoadError() (which joins the
// per-file load errors, including screenshot_sources) fails fast.
func TestScreenshotSourcesYAML_LoadsCleanly(t *testing.T) {
	if err := parser.LoadError(); err != nil {
		t.Fatalf("dataset load failed (screenshot_sources included): %v", err)
	}
	if len(parser.Sources()) == 0 {
		t.Fatal("Sources() is empty — YAML parsed but registered no entries")
	}
}

// TestScreenshotSourcesYAML_CoversCanonicalFilenames asserts that
// the three canonical capture-tool filenames each match exactly one
// source (and that the first-match-wins regex captures the six
// expected groups). Regression catches a YAML edit that breaks the
// existing parser callsites in pkg/correlate/correlation.go.
func TestScreenshotSourcesYAML_CoversCanonicalFilenames(t *testing.T) {
	cases := []struct {
		filename string
		wantName string
	}{
		{"Overwatch 2 Screenshot 2026.05.10 - 19.57.14.89.png", "nvidia"},
		{"ScreenShot_26-06-07_22-59-52-000.jpg", "prntscn"},
		{"Screenshot 2026-06-07 224855.png", "snip"},
		{"20260609000031_1.jpg", "steam"},
		// Multi-monitor Steam: `_N>1` matches the same source.
		{"20260609000031_2.jpg", "steam"},
		// AMD Radeon ReLive, game not recognized: minute precision, `_N`
		// counts captures within the minute.
		{"unknown_2026.12.28-22.45_1.png", "relive"},
		// ReLive with Overwatch recognized. Nvidia's "Overwatch 2 Screenshot "
		// prefix must not claim it, nor this one claim Nvidia's.
		{"Overwatch 2_2026.12.28-22.57_1.png", "relive-ow"},
	}
	for _, tc := range cases {
		t.Run(tc.wantName, func(t *testing.T) {
			hit := firstMatchingSource(t, tc.filename)
			if hit == nil {
				t.Fatalf("no source matched %q", tc.filename)
			}
			if hit.Name != tc.wantName {
				t.Errorf("first-match source = %q, want %q", hit.Name, tc.wantName)
			}
		})
	}
}

// Installed copies read the sources YAML through the in-app data update
// and index all six captures, so an entry with fewer groups would crash
// them. The loader refuses one.
func TestValidateDataYAML_RefusesASourceWithoutSixCaptures(t *testing.T) {
	yaml := []byte(`sources:
  - name: short
    prefix: "x_"
    regex: '^x_(\d{4})(\d{2})(\d{2})(\d{2})(\d{2})$'
    year_offset: 0
    example: "x_202612282245"
`)
	if err := parser.ValidateDataYAML("screenshot_sources.yaml", yaml); err == nil {
		t.Fatal("a five-capture source loaded; it would crash installed copies")
	}
}

// firstMatchingSource walks Sources() in order and returns the first entry
// whose prefix + regex both match filename (the same first-match-wins rule
// pkg/correlate/correlation.go applies), failing the test when a match produces
// the wrong group count. nil when no source matches.
func firstMatchingSource(t *testing.T, filename string) *parser.ScreenshotSource {
	t.Helper()
	sources := parser.Sources()
	for i := range sources {
		s := &sources[i]
		if len(s.Prefix) == 0 || !startsWith(filename, s.Prefix) {
			continue
		}
		m := s.Regex.FindStringSubmatch(filename)
		if m == nil {
			continue
		}
		if len(m) != 7 { // index 0 is the full match + 6 groups
			t.Fatalf("source %q matched %q but produced %d groups, want 6", s.Name, filename, len(m)-1)
		}
		return s
	}
	return nil
}

// startsWith is a stand-in for strings.HasPrefix kept inline to
// avoid the strings import in the test file (consistency with the
// other parser test files that don't import strings).
func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
