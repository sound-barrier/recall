package notices

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrUnclassified means a license text matched no known license, or
	// more than one, and no override declares it.
	ErrUnclassified = errors.New("license not recognized; declare it in an override")
	// ErrLicenseNotAllowed means a component's license is not one Recall
	// may ship under its own terms.
	ErrLicenseNotAllowed = errors.New("license not on the allowlist")
	// ErrNoLicenseText means a component has no license file to reproduce.
	ErrNoLicenseText = errors.New("no license text to ship")
	// ErrNoSource means a copyleft component has no link to its source.
	ErrNoSource = errors.New("copyleft component has no source link")
)

// allowedLicenses are the SPDX identifiers whose terms a binary distribution
// meets by reproducing the license and notice texts. Anything else, copyleft
// above all, fails the generator until someone decides what it requires.
var allowedLicenses = map[string]bool{
	"0BSD": true, "Apache-2.0": true, "BSD-2-Clause": true, "BSD-3-Clause": true,
	"BlueOak-1.0.0": true, "bzip2-1.0.6": true, "CC0-1.0": true, "curl": true,
	"IJG": true, "ISC": true, "libpng-2.0": true, "libtiff": true, "MIT": true,
	"MIT-0": true, "Unlicense": true, "Zlib": true,
}

// bundledCopyleft are allowed only for a bundled component, which Recall
// runs as a separate program rather than linking, and only with a Source
// link: each is taken under its version-3 terms, which a binary distribution
// meets by reproducing the license and pointing at the exact source
// (GPLv3 §6(d)). A Go module or npm package under one would be linked into
// Recall itself and still fails.
var bundledCopyleft = map[string]bool{
	"GPL-2.0-or-later": true, "GPL-3.0-or-later": true, "GCC-exception-3.1": true,
	"LGPL-2.1-or-later": true, "LGPL-3.0-or-later": true,
}

// licenseSignatures recognize a license by phrases its text must contain.
// The first two BSD entries are tried in order: a 3-clause text also holds
// every 2-clause phrase.
var licenseSignatures = []struct {
	id      string
	phrases []string
}{
	{"Apache-2.0", []string{"Apache License", "Version 2.0"}},
	{"MIT", []string{"Permission is hereby granted, free of charge"}},
	{"BSD-3-Clause", []string{"Redistribution and use in source and binary forms", "Neither the name"}},
	{"BSD-2-Clause", []string{"Redistribution and use in source and binary forms"}},
	{"ISC", []string{"Permission to use, copy, modify, and/or distribute this software for any"}},
}

// classify names the one license text matches. A text that matches none, or
// two unrelated licenses (a dual-licensed file), is ErrUnclassified.
func classify(text string) (string, error) {
	var found []string
	for _, sig := range licenseSignatures {
		if containsAll(text, sig.phrases) && !bsdFamilyAlready(found, sig.id) {
			found = append(found, sig.id)
		}
	}
	if len(found) != 1 {
		return "", fmt.Errorf("%w (matched %v)", ErrUnclassified, found)
	}
	return found[0], nil
}

func containsAll(text string, phrases []string) bool {
	for _, phrase := range phrases {
		if !strings.Contains(text, phrase) {
			return false
		}
	}
	return true
}

func bsdFamilyAlready(found []string, id string) bool {
	return id == "BSD-2-Clause" && len(found) > 0 && found[len(found)-1] == "BSD-3-Clause"
}

// checkAllowed refuses a component unless every license in its SPDX
// expression is on the allowlist, or is copyleft it may carry. It is
// stricter than SPDX's OR needs, on purpose: a choice that includes a
// disallowed license is still worth a human look.
func checkAllowed(c Component) error {
	copyleft := false
	for _, id := range strings.FieldsFunc(c.License, isExpressionSeparator) {
		switch {
		case id == "AND" || id == "OR" || id == "WITH" || allowedLicenses[id]:
		case bundledCopyleft[id] && c.Ecosystem == EcosystemBundled:
			copyleft = true
		default:
			return fmt.Errorf("%w: %s", ErrLicenseNotAllowed, id)
		}
	}
	if copyleft && c.Source == "" {
		return ErrNoSource
	}
	return nil
}

func isExpressionSeparator(r rune) bool {
	return r == ' ' || r == '(' || r == ')'
}
