package notices_test

import (
	"encoding/json"
	"strings"
	"testing"

	"recall/pkg/notices"
)

// What the generator writes is what the app reads back.
func TestParse_ReadsWhatTheGeneratorWrites(t *testing.T) {
	comps := collectFixture(t, nil)
	data, err := json.Marshal(comps)
	if err != nil {
		t.Fatal(err)
	}
	list, err := notices.Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !list.Included || len(list.Components) != len(comps) {
		t.Errorf("Parse = included %v with %d components, want %d", list.Included, len(list.Components), len(comps))
	}
}

func TestParse_RefusesAMalformedList(t *testing.T) {
	if _, err := notices.Parse([]byte(`{"not": "a list"}`)); err == nil {
		t.Error("Parse of an object = nil error, want a decode error")
	}
}

// A test binary is a build that generated no notices, unless a developer ran
// the generator first; either way Load must answer rather than fail.
func TestLoad_AnswersWhetherOrNotTheBuildGeneratedNotices(t *testing.T) {
	list, err := notices.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !list.Included && len(list.Components) != 0 {
		t.Errorf("a build without notices returned %d components", len(list.Components))
	}
}

func TestRenderText_NamesEveryComponentWithItsTexts(t *testing.T) {
	comps := []notices.Component{{
		Name: "a", Version: "1.0.0", Ecosystem: "npm", License: "MIT",
		Texts: []notices.Text{{File: "LICENSE", Body: "Permission is hereby granted"}},
	}}
	got := notices.RenderText(comps)
	for _, want := range []string{"a 1.0.0", "License: MIT", "Permission is hereby granted"} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered text is missing %q:\n%s", want, got)
		}
	}
}

func TestRenderText_LinksSourceAndOffersItWhenAComponentHasOne(t *testing.T) {
	comps := []notices.Component{{
		Name: "libiconv", Version: "1.18-1", Ecosystem: "bundled", License: "LGPL-2.1-or-later",
		Source: "https://repo.example/sources/libiconv-1.18-1.src.tar.zst",
	}}
	got := notices.RenderText(comps)
	for _, want := range []string{"Source: https://repo.example/sources/libiconv-1.18-1.src.tar.zst", notices.SourceOffer} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered text is missing %q:\n%s", want, got)
		}
	}
	if plain := notices.RenderText([]notices.Component{{Name: "a", Version: "1", License: "MIT"}}); strings.Contains(plain, notices.SourceOffer) {
		t.Error("a list with no source links still carries the source offer")
	}
}
