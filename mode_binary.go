package installer

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"webtyp.com/update"
)

// Errors of InstallBinary that are wiring mistakes, not network failures.
var (
	ErrUnsignedTool = errors.New("installer: a Binary tool needs a Signer; an unsigned release is never installed")
	ErrNoVerifier   = errors.New("installer: Deps.VerifyRelease is required to install a Binary tool")
)

// InstallBinary handles the installation of tools from GitHub releases.
func (ins *Installer) InstallBinary(t Tool, d *Deps) error {
	if t.Signer.Repo == "" || t.Signer.File == "" {
		return ErrUnsignedTool
	}
	if d.VerifyRelease == nil {
		return ErrNoVerifier
	}
	version := t.Version
	if version == "" {
		v, err := update.ResolveLatestVersion(t.Source, d.Download)
		if err != nil {
			return fmt.Errorf("failed to resolve latest version: %w", err)
		}
		version = strings.TrimPrefix(v, "v")
	}

	osStr := runtime.GOOS
	archStr := runtime.GOARCH

	asset := fmt.Sprintf("%s-%s-%s", t.Name, osStr, archStr)
	if osStr == "windows" {
		asset += ".exe"
	}

	base := fmt.Sprintf("%s/releases/download/v%s", t.Source, version)
	url := fmt.Sprintf("%s/%s", base, asset)

	data, err := d.Download(url)
	if err != nil {
		return fmt.Errorf("download failed from %s: %w", url, err)
	}

	// #1 SECURITY: the release workflow signed the checksums (keyless), then the asset matches them
	sums, err := d.Download(base + "/" + update.ChecksumsAsset)
	if err != nil {
		return fmt.Errorf("failed to download checksums: %w", err)
	}
	bundle, err := d.Download(base + "/" + update.ChecksumsBundleAsset)
	if err != nil {
		return fmt.Errorf("failed to download the checksums signature: %w", err)
	}
	if err := d.VerifyRelease(sums, bundle, t.Signer, "v"+version); err != nil {
		return err
	}
	if err := update.VerifyChecksum(asset, data, sums); err != nil {
		return err
	}

	// Move to bin
	targetPath := getInstallPath(t.Name)

	// Ensure the parent directory exists
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("failed to create bin directory: %w", err)
	}

	dst, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
	if err != nil {
		return fmt.Errorf("failed to open destination path %s: %w", targetPath, err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, bytes.NewReader(data)); err != nil {
		return fmt.Errorf("failed to copy binary: %w", err)
	}

	return nil
}

func getInstallPath(name string) string {
	gopath := os.Getenv("GOPATH")
	if gopath == "" {
		home, _ := os.UserHomeDir()
		gopath = filepath.Join(home, "go")
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(gopath, "bin", name+".exe")
	}
	return filepath.Join(gopath, "bin", name)
}
