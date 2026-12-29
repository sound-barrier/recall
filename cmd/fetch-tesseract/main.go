// Command fetch-tesseract stages the Tesseract that Recall's Windows
// installer bundles: it downloads the MSYS2 packages pinned in
// third_party/tesseract/packages.yaml, checks each against its SHA-256, and
// copies only the files the installer ships into build/windows/tesseract/
// (tesseract.exe and its DLLs at the root, the English model in tessdata/).
// task build-windows-installer runs it before makensis.
//
// Usage, from the repository root:
//
//	fetch-tesseract                   stage the payload
//	fetch-tesseract -verify-sources   also check every package's source link
//
// Downloads are kept in tmp/msys2-packages/ and reused while their hash
// still matches.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"recall/pkg/winpayload"
)

const (
	manifestFile = "third_party/tesseract/packages.yaml"
	outDir       = "build/windows/tesseract"
	workDir      = "tmp/msys2-packages"
)

func main() {
	verifySources := flag.Bool("verify-sources", false, "also check that every package's source link resolves")
	flag.Parse()
	if err := run(*verifySources); err != nil {
		fmt.Fprintln(os.Stderr, "fetch-tesseract:", err)
		os.Exit(1)
	}
}

func run(verifySources bool) error {
	body, err := os.ReadFile(manifestFile)
	if err != nil {
		return err
	}
	m, err := winpayload.Parse(body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client := &http.Client{Timeout: 5 * time.Minute}
	if verifySources {
		if err := checkSources(ctx, client, m); err != nil {
			return err
		}
	}
	// A file dropped from the manifest must not linger in the next installer.
	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := os.MkdirAll(workDir, 0o750); err != nil {
		return err
	}
	if err := winpayload.Fetch(ctx, client, m, workDir, outDir); err != nil {
		return err
	}
	fmt.Printf("[ recall ] ✓  %d pinned MSYS2 packages staged in %s\n", len(m.Packages), outDir)
	return nil
}

// checkSources fails on any package whose source link does not resolve: the
// About dialog points at each one as the place to get the exact source.
func checkSources(ctx context.Context, client *http.Client, m winpayload.Manifest) error {
	var errs []error
	for _, p := range m.Packages {
		url := m.SourceURL(p)
		req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			errs = append(errs, fmt.Errorf("%s: HEAD %s: %s", p.Name, url, resp.Status))
		}
	}
	return errors.Join(errs...)
}
