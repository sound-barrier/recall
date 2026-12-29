package notices_test

import (
	"errors"
	"strings"
	"testing"

	"recall/pkg/notices"
)

func fixtureSources() notices.Sources {
	return notices.Sources{
		GoModules: []notices.GoModule{
			{Path: "example.com/mitmod", Version: "v1.0.0", Dir: "testdata/gomod/mitmod"},
			{Path: "example.com/bsdmod", Version: "v0.2.0", Dir: "testdata/gomod/bsdmod"},
		},
		GoToolchain: notices.GoToolchain{Version: "go1.27.5", Root: "testdata/goroot"},
		NPMRoot:     "testdata/npm",
		RepoRoot:    "testdata/repo",
		Manifest: notices.Manifest{
			Overrides: map[string]notices.Override{
				"npm:nolic": {Files: []string{"third_party/licenses/nolic.txt"}, Why: "ships no license file"},
			},
		},
	}
}

func collectFixture(t *testing.T, mutate func(*notices.Sources)) []notices.Component {
	t.Helper()
	src := fixtureSources()
	if mutate != nil {
		mutate(&src)
	}
	got, err := notices.Collect(src)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	return got
}

func find(t *testing.T, comps []notices.Component, ecosystem, name, version string) notices.Component {
	t.Helper()
	for _, c := range comps {
		if c.Ecosystem == ecosystem && c.Name == name && c.Version == version {
			return c
		}
	}
	t.Fatalf("no %s component %s %s in %+v", ecosystem, name, version, comps)
	return notices.Component{}
}

func fileNames(c notices.Component) []string {
	names := make([]string, 0, len(c.Texts))
	for _, text := range c.Texts {
		names = append(names, text.File)
	}
	return names
}

func TestCollect_ClassifiesGoModulesFromTheirLicenseText(t *testing.T) {
	comps := collectFixture(t, nil)
	if got := find(t, comps, "go", "example.com/mitmod", "v1.0.0").License; got != "MIT" {
		t.Errorf("mitmod license = %q, want MIT", got)
	}
	bsd := find(t, comps, "go", "example.com/bsdmod", "v0.2.0")
	if bsd.License != "BSD-3-Clause" {
		t.Errorf("bsdmod license = %q, want BSD-3-Clause", bsd.License)
	}
	// Apache-2.0 and others require a NOTICE file to travel with the work.
	if names := fileNames(bsd); strings.Join(names, ",") != "LICENSE,NOTICE" {
		t.Errorf("bsdmod texts = %v, want LICENSE and NOTICE", names)
	}
}

func TestCollect_IncludesTheGoStandardLibrary(t *testing.T) {
	std := find(t, collectFixture(t, nil), "go", "Go standard library", "go1.27.5")
	if std.License != "BSD-3-Clause" || len(std.Texts) != 1 {
		t.Errorf("Go standard library = %+v, want BSD-3-Clause with its LICENSE", std)
	}
}

func TestCollect_RefusesAModuleItCannotClassify(t *testing.T) {
	src := fixtureSources()
	src.GoModules = append(src.GoModules, notices.GoModule{Path: "example.com/dualmod", Version: "v3.0.0", Dir: "testdata/gomod/dualmod"})
	if _, err := notices.Collect(src); !errors.Is(err, notices.ErrUnclassified) {
		t.Fatalf("Collect with a dual-licensed module = %v, want ErrUnclassified", err)
	}

	src.Manifest.Overrides["go:example.com/dualmod"] = notices.Override{License: "MIT AND Apache-2.0", Why: "both licenses in one file"}
	comps, err := notices.Collect(src)
	if err != nil {
		t.Fatalf("Collect with an override: %v", err)
	}
	if got := find(t, comps, "go", "example.com/dualmod", "v3.0.0").License; got != "MIT AND Apache-2.0" {
		t.Errorf("dualmod license = %q, want the override", got)
	}
}

func TestCollect_RefusesAComponentWithNoLicenseText(t *testing.T) {
	src := fixtureSources()
	src.GoModules = append(src.GoModules, notices.GoModule{Path: "example.com/nolicense", Version: "v1.0.0", Dir: "testdata/gomod/nolicense"})
	src.Manifest.Overrides["go:example.com/nolicense"] = notices.Override{License: "MIT", Why: "declared without a text"}
	if _, err := notices.Collect(src); !errors.Is(err, notices.ErrNoLicenseText) {
		t.Fatalf("Collect with no license file = %v, want ErrNoLicenseText", err)
	}
}

func TestCollect_WalksOnlyTheRuntimeNPMTreeAsNPMResolvesIt(t *testing.T) {
	comps := collectFixture(t, nil)
	find(t, comps, "npm", "a", "1.2.0")
	b := find(t, comps, "npm", "b", "2.0.1")
	if strings.Join(fileNames(b), ",") != "LICENSE.md,NOTICE" {
		t.Errorf("b texts = %v, want LICENSE.md and NOTICE", fileNames(b))
	}
	// a asks for c ^1 and gets the hoisted copy; b asks for c ^3 and gets
	// the one nested under it. Both ship.
	if got := find(t, comps, "npm", "c", "1.0.0").License; got != "MIT" {
		t.Errorf("hoisted c license = %q, want MIT", got)
	}
	if got := find(t, comps, "npm", "c", "3.1.0").License; got != "ISC" {
		t.Errorf("nested c license = %q, want ISC", got)
	}
	for _, c := range comps {
		if c.Name == "devonly" || c.Name == "absent-peer" {
			t.Errorf("collected %s, which never ships", c.Name)
		}
	}
}

func TestCollect_TakesAMissingLicenseTextFromAnOverride(t *testing.T) {
	nolic := find(t, collectFixture(t, nil), "npm", "nolic", "1.0.0")
	if len(nolic.Texts) != 1 || !strings.Contains(nolic.Texts[0].Body, "Permission is hereby granted") {
		t.Errorf("nolic texts = %+v, want the override's file", nolic.Texts)
	}
}

// Two installed copies of one package can differ in what they ship, so an
// override can name the version it is for.
func TestCollect_AVersionedOverrideAppliesToThatCopyOnly(t *testing.T) {
	comps := collectFixture(t, func(src *notices.Sources) {
		src.Manifest.Overrides["npm:c@3.1.0"] = notices.Override{License: "MIT", Why: "test"}
	})
	if got := find(t, comps, "npm", "c", "3.1.0").License; got != "MIT" {
		t.Errorf("c 3.1.0 license = %q, want the versioned override", got)
	}
	if got := find(t, comps, "npm", "c", "1.0.0").License; got != "MIT" {
		t.Errorf("c 1.0.0 license = %q, want its own", got)
	}
}

func TestCollect_RefusesALicenseOffTheAllowlist(t *testing.T) {
	src := fixtureSources()
	src.Manifest.Overrides["npm:a"] = notices.Override{License: "GPL-3.0-only", Why: "test"}
	if _, err := notices.Collect(src); !errors.Is(err, notices.ErrLicenseNotAllowed) {
		t.Fatalf("Collect with a GPL component = %v, want ErrLicenseNotAllowed", err)
	}
}

func TestCollect_AddsBundledComponents(t *testing.T) {
	comps := collectFixture(t, func(src *notices.Sources) {
		src.Manifest.Bundled = []notices.Bundled{{
			Name: "Tool", Version: "5.5.3", License: "Apache-2.0",
			Files: []string{"third_party/licenses/nolic.txt"},
		}}
	})
	tool := find(t, comps, "bundled", "Tool", "5.5.3")
	if tool.License != "Apache-2.0" || len(tool.Texts) != 1 {
		t.Errorf("bundled Tool = %+v", tool)
	}
}

// A devDependency that copies its own runtime into the bundle ships, so a
// bundled entry can name it and take its version and license from the lock.
func TestCollect_BundledEntryCanComeFromAnNPMPackage(t *testing.T) {
	comps := collectFixture(t, func(src *notices.Sources) {
		src.Manifest.Bundled = []notices.Bundled{{Name: "a (generated runtime)", NPMPackage: "a"}}
	})
	got := find(t, comps, "bundled", "a (generated runtime)", "1.2.0")
	if got.License != "MIT" || len(got.Texts) != 1 {
		t.Errorf("bundled from npm = %+v", got)
	}
}

func TestCollect_OrderIsStable(t *testing.T) {
	first := collectFixture(t, nil)
	second := collectFixture(t, nil)
	for i := range first {
		if first[i].Ecosystem != second[i].Ecosystem || first[i].Name != second[i].Name || first[i].Version != second[i].Version {
			t.Fatalf("order differs at %d: %+v vs %+v", i, first[i], second[i])
		}
	}
}

// The Tesseract payload carries LGPL and GPL libraries. Recall runs it as a
// separate program and links each one's exact source, which is what those
// licenses ask of a binary distribution; a Go module or npm package under
// them would be linked into Recall itself, which is a different question.
func TestCollect_AllowsCopyleftOnlyForBundledComponentsWithASource(t *testing.T) {
	const src = "https://repo.example/sources/libiconv-1.18-1.src.tar.zst"
	comps := collectFixture(t, func(s *notices.Sources) {
		s.Manifest.Bundled = []notices.Bundled{{
			Name: "libiconv", Version: "1.18-1", License: "LGPL-2.1-or-later",
			Files: []string{"third_party/licenses/nolic.txt"}, Source: src,
		}}
	})
	if got := find(t, comps, "bundled", "libiconv", "1.18-1").Source; got != src {
		t.Errorf("libiconv source = %q, want %q", got, src)
	}

	s := fixtureSources()
	s.Manifest.Overrides["npm:a"] = notices.Override{License: "LGPL-2.1-or-later", Why: "test"}
	if _, err := notices.Collect(s); !errors.Is(err, notices.ErrLicenseNotAllowed) {
		t.Errorf("Collect with an LGPL npm package = %v, want ErrLicenseNotAllowed", err)
	}
}

func TestCollect_RefusesCopyleftWithNoSourceLink(t *testing.T) {
	s := fixtureSources()
	s.Manifest.Bundled = []notices.Bundled{{
		Name: "libjbig", Version: "2.1-1", License: "GPL-2.0-or-later",
		Files: []string{"third_party/licenses/nolic.txt"},
	}}
	if _, err := notices.Collect(s); !errors.Is(err, notices.ErrNoSource) {
		t.Fatalf("Collect with copyleft and no source = %v, want ErrNoSource", err)
	}
}

func TestCollect_AllowsThePermissiveNoticeLicensesTheTesseractLibrariesUse(t *testing.T) {
	collectFixture(t, func(s *notices.Sources) {
		s.Manifest.Bundled = []notices.Bundled{{
			Name: "libjpeg-turbo", Version: "3.1.3-1", License: "IJG AND BSD-3-Clause AND Zlib AND curl AND libpng-2.0 AND libtiff AND bzip2-1.0.6",
			Files: []string{"third_party/licenses/nolic.txt"},
		}}
	})
}
