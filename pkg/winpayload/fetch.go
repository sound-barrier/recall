package winpayload

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

// ErrChecksum means a downloaded package is not the one packages.yaml pins.
var ErrChecksum = errors.New("package checksum mismatch")

// Fetch downloads every package into workDir, verifies each against its
// pinned SHA-256, and copies the shipped files into outDir. A package
// already in workDir with the right hash is not downloaded again. Nothing
// from a package is written to outDir before its hash is checked.
//
// Extraction runs tar with zstd support (GNU tar 1.31+ or bsdtar).
func Fetch(ctx context.Context, client *http.Client, m Manifest, workDir, outDir string) error {
	for _, p := range m.Packages {
		archive, err := download(ctx, client, m.PackageURL(p), filepath.Join(workDir, p.File), p.SHA256)
		if err != nil {
			return fmt.Errorf("%s %s: %w", p.Name, p.Version, err)
		}
		if err := extract(ctx, archive, filepath.Join(workDir, p.Name), p.Ship, outDir); err != nil {
			return fmt.Errorf("%s %s: %w", p.Name, p.Version, err)
		}
	}
	return nil
}

func download(ctx context.Context, client *http.Client, url, dest, wantSHA string) (string, error) {
	if sha, err := fileSHA256(dest); err == nil && sha == wantSHA {
		return dest, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	if got := hex.EncodeToString(sum[:]); got != wantSHA {
		return "", fmt.Errorf("%w: %s is %s, packages.yaml pins %s", ErrChecksum, url, got, wantSHA)
	}
	return dest, os.WriteFile(dest, body, 0o600)
}

func fileSHA256(path string) (string, error) {
	body, err := os.ReadFile(path) //nolint:gosec // a package file this command downloaded into its own work dir
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

func extract(ctx context.Context, archive, scratch string, members []string, outDir string) error {
	if err := os.MkdirAll(scratch, 0o750); err != nil {
		return err
	}
	args := append([]string{"--zstd", "-xf", archive, "-C", scratch}, members...)
	cmd := exec.CommandContext(ctx, "tar", args...) //nolint:gosec // members are validated archive paths from the reviewed manifest
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("tar: %w: %s", err, stderr.String())
	}
	for _, member := range members {
		if err := place(filepath.Join(scratch, filepath.FromSlash(member)), member, outDir); err != nil {
			return err
		}
	}
	return nil
}

func place(src, member, outDir string) error {
	rel, err := InstallPath(member)
	if err != nil {
		return err
	}
	body, err := os.ReadFile(src) //nolint:gosec // extracted from a verified package into the work dir
	if err != nil {
		return err
	}
	dest := filepath.Join(outDir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return err
	}
	return os.WriteFile(dest, body, 0o644) //nolint:gosec // installer payload, world-readable like the rest of the install
}
