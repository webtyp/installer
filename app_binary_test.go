package installer

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"webtyp.com/update/keyless"
)

// EXPECTED: the catalog installs the `webtyp` binary from the public
// distribution repo webtyp/app (not the outdated webtyp-cli/webtyp-server
// pointing at webtyp/webtyp). Single tool, Binary mode.
func TestTools_WebTypFromAppRepo(t *testing.T) {
	var found *Tool
	for i := range Tools {
		if Tools[i].Name == "webtyp" {
			found = &Tools[i]
			break
		}
	}
	if found == nil {
		t.Fatal("expected a 'webtyp' tool installing the app binary")
	}
	if found.Mode != Binary {
		t.Errorf("webtyp must use Binary mode, got %v", found.Mode)
	}
	if found.Source != "https://github.com/webtyp/app" {
		t.Errorf("webtyp must be sourced from webtyp/app, got %q", found.Source)
	}
	if found.Signer != (keyless.Workflow{Repo: "webtyp/core", File: "release.yml"}) {
		t.Errorf("webtyp releases must be accepted only with the release workflow's signature, got %+v", found.Signer)
	}
}

var testSigner = keyless.Workflow{Repo: "acme/core", File: "release.yml"}

func acceptRelease(sums, bundle []byte, signer keyless.Workflow, tag string) error { return nil }

// releaseRoutes serves a release whose asset matches checksums.txt, with bundle as its signature.
func releaseRoutes(bin []byte, bundle string) func(string) ([]byte, error) {
	asset := fmt.Sprintf("webtyp-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		asset += ".exe"
	}
	sum := sha256.Sum256(bin)
	base := "https://github.com/webtyp/app/releases/download/v0.3.0/"
	routes := map[string][]byte{
		base + asset:                         bin,
		base + "checksums.txt":               fmt.Appendf(nil, "%s  %s\n", hex.EncodeToString(sum[:]), asset),
		base + "checksums.txt.sigstore.json": []byte(bundle),
	}
	return func(url string) ([]byte, error) {
		if b, ok := routes[url]; ok {
			return b, nil
		}
		return nil, fmt.Errorf("unexpected url: %s", url)
	}
}

// EXPECTED (audit A5): a release whose checksums the signer did not sign is refused (InstallBinary returns before opening the install path),
// even when the binary matches checksums.txt; the verifier gets the signer and the tag being installed.
func TestInstallBinary_RefusesForgedSignature(t *testing.T) {
	tool := Tool{Mode: Binary, Name: "webtyp", Source: "https://github.com/webtyp/app", Version: "0.3.0", Signer: testSigner}
	var gotSigner keyless.Workflow
	var gotTag string
	d := &Deps{
		Download: releaseRoutes([]byte("attacker-binary"), "forged"),
		VerifyRelease: func(sums, bundle []byte, signer keyless.Workflow, tag string) error {
			gotSigner, gotTag = signer, tag
			return errors.New("signature rejected")
		},
	}
	if err := New().InstallBinary(tool, d); err == nil {
		t.Fatal("a forged signature must fail the install")
	}
	if gotSigner != testSigner || gotTag != "v0.3.0" {
		t.Errorf("verifier must get the tool's signer and the tag, got %+v %q", gotSigner, gotTag)
	}
}

// EXPECTED: a Binary tool without a Signer, or Deps without a verifier, installs nothing (closed by default).
func TestInstallBinary_UnsignedToolOrNoVerifierRefused(t *testing.T) {
	d := &Deps{Download: releaseRoutes([]byte("bin"), "x"), VerifyRelease: acceptRelease}
	if err := New().InstallBinary(Tool{Mode: Binary, Name: "webtyp", Source: "https://github.com/webtyp/app", Version: "0.3.0"}, d); err != ErrUnsignedTool {
		t.Errorf("want ErrUnsignedTool, got %v", err)
	}
	d.VerifyRelease = nil
	if err := New().InstallBinary(Tool{Mode: Binary, Name: "webtyp", Source: "https://github.com/webtyp/app", Version: "0.3.0", Signer: testSigner}, d); err != ErrNoVerifier {
		t.Errorf("want ErrNoVerifier, got %v", err)
	}
}

// EXPECTED: InstallBinary downloads the RAW gorelease asset
// (webtyp-{os}-{arch}[.exe]) directly — no archive, no version-in-name,
// matching what `gorelease` publishes and the low-level curl fallback.
func TestInstallBinary_DownloadsRawGoreleaseAsset(t *testing.T) {
	ins := New()
	tool := Tool{
		Mode:    Binary,
		Name:    "webtyp",
		Source:  "https://github.com/webtyp/app",
		Version: "0.3.0",
		Signer:  testSigner,
	}

	var gotURL string
	d := &Deps{
		VerifyRelease: acceptRelease,
		Download: func(url string) ([]byte, error) {
			gotURL = url
			// Stop here: we only assert the URL shape, not the install.
			return nil, fmt.Errorf("captured url")
		},
	}

	_ = ins.InstallBinary(tool, d)

	asset := fmt.Sprintf("webtyp-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		asset += ".exe"
	}
	want := fmt.Sprintf("https://github.com/webtyp/app/releases/download/v0.3.0/%s", asset)

	if gotURL != want {
		t.Errorf("expected raw gorelease asset URL\n want: %s\n  got: %s", want, gotURL)
	}
}

// EXPECTED: with no pinned Version, the installer must query the latest published
// release (GitHub API releases/latest) and use that tag for the download URL —
// so publishing a new webtyp/app version does NOT require updating the installer.
func TestInstallBinary_ResolvesLatestVersion(t *testing.T) {
	ins := New()
	tool := Tool{
		Mode:    Binary,
		Name:    "webtyp",
		Source:  "https://github.com/webtyp/app",
		Version: "", // empty = resolve latest at runtime, do not hardcode
		Signer:  testSigner,
	}

	var assetURL string
	d := &Deps{
		VerifyRelease: acceptRelease,
		Download: func(url string) ([]byte, error) {
			if strings.Contains(url, "api.github.com") && strings.Contains(url, "releases/latest") {
				return []byte(`{"tag_name":"v0.9.9"}`), nil
			}
			assetURL = url
			return nil, fmt.Errorf("captured asset url")
		},
	}

	_ = ins.InstallBinary(tool, d)

	if !strings.Contains(assetURL, "v0.9.9") {
		t.Errorf("expected asset URL to use the resolved latest tag v0.9.9, got: %q", assetURL)
	}
}

// NOTE (self-update refactor): TestVerifyChecksum_RejectsMismatch was MOVED to
// webtyp.com/update (checksum_test.go: TestVerifyChecksum). The installer
// now consumes update.VerifyChecksum, so the contract is tested there.
