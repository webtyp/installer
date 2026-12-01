package installer

import (
	"fmt"
	"strings"

	"webtyp.com/update"
	"webtyp.com/update/keyless"
)

// The installer's own distribution: install.sh and install.ps1 download it from InstallerRepo's releases and run it
// only after cosign checks that InstallerRepo's release workflow signed its checksums (audit D19).
const (
	InstallerRepo = "webtyp/installer"
	InstallerCmd  = "webtyp-installer"
)

// CosignVersion is the cosign release the bootstrap scripts download to verify the installer; each binary is pinned
// by its sha256 (cosignSHA256), so the scripts trust nothing they fetch without checking it.
const CosignVersion = "v3.1.6"

var cosignSHA256 = map[update.Target]string{
	{GOOS: "linux", GOARCH: "amd64"}:   "318a99ade4156a0c4113aa983b46c0a0830fa7896a096c63121ee47b610a94c6",
	{GOOS: "linux", GOARCH: "arm64"}:   "bbb2ebc765f483cf9fac42da8763dddc2b55b350ee12ea0c44a520a6d6d52334",
	{GOOS: "darwin", GOARCH: "amd64"}:  "a91eebd5824c1d40a2f3fb730a65f470ec0acf99e5c63dc7b79c322eeb9b5549",
	{GOOS: "darwin", GOARCH: "arm64"}:  "0ce6045c42e9f21427b3a8b70d54b130ca35cdd88a38358cc303fc6fec7366ba",
	{GOOS: "windows", GOARCH: "amd64"}: "0a5abb35f16b18266d6f3991cb69f8933c4449c1eafb475ae57bde554b273ddf",
}

const (
	scriptHeaderSh  = "# GENERATED FILE — do not edit manually.\n# Produced by webtyp.com/installer (InstallScriptSh) and kept in sync by a test.\n"
	scriptHeaderPs1 = "# GENERATED FILE — do not edit manually.\n# Produced by webtyp.com/installer (InstallScriptPs1) and kept in sync by a test.\n"
	githubURL       = "https://github.com/"
	cosignRelease   = "https://github.com/sigstore/cosign/releases/download/"
)

// InstallScriptSh is scripts/install.sh: Linux and macOS.
func InstallScriptSh() string {
	signer := keyless.ReleaseOf(InstallerRepo)
	var pins strings.Builder
	for _, t := range update.ReleaseTargets {
		if t.GOOS == "windows" {
			continue
		}
		fmt.Fprintf(&pins, "  %s-%s) COSIGN_SHA=%s ;;\n", t.GOOS, t.GOARCH, cosignSHA256[t])
	}
	return "#!/bin/bash\n" + scriptHeaderSh + `set -euo pipefail

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$(uname -m)" in
  x86_64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac
case "$OS-$ARCH" in
` + pins.String() + `  *) echo "Unsupported platform: $OS-$ARCH" >&2; exit 1 ;;
esac

sha256() { if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi; }

LATEST=$(curl -fsSLI -o /dev/null -w '%{url_effective}' ` + githubURL + InstallerRepo + `/releases/latest)
TAG=${LATEST##*/}
BASE="` + githubURL + InstallerRepo + `/releases/download/$TAG"
BIN="` + InstallerCmd + `-$OS-$ARCH"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

echo "Downloading $BIN $TAG..."
curl -fsSL -o "$WORK/$BIN" "$BASE/$BIN"
curl -fsSL -o "$WORK/` + update.ChecksumsAsset + `" "$BASE/` + update.ChecksumsAsset + `"
curl -fsSL -o "$WORK/` + update.ChecksumsBundleAsset + `" "$BASE/` + update.ChecksumsBundleAsset + `"
curl -fsSL -o "$WORK/cosign" "` + cosignRelease + CosignVersion + `/cosign-$OS-$ARCH"
[ "$(sha256 "$WORK/cosign")" = "$COSIGN_SHA" ] || { echo "cosign does not match its pinned sha256" >&2; exit 1; }
chmod +x "$WORK/cosign"

"$WORK/cosign" verify-blob --bundle "$WORK/` + update.ChecksumsBundleAsset + `" \
  --certificate-identity "` + signer.Identity("$TAG") + `" \
  --certificate-oidc-issuer ` + keyless.GitHubActionsIssuer + ` "$WORK/` + update.ChecksumsAsset + `"
WANT=$(awk -v f="$BIN" '$2 == f {print $1}' "$WORK/` + update.ChecksumsAsset + `")
[ -n "$WANT" ] && [ "$(sha256 "$WORK/$BIN")" = "$WANT" ] || { echo "$BIN does not match the signed checksums" >&2; exit 1; }

chmod +x "$WORK/$BIN"
"$WORK/$BIN" "$@"
`
}

// InstallScriptPs1 is scripts/install.ps1: Windows (amd64; ARM64 runs it emulated).
func InstallScriptPs1() string {
	signer := keyless.ReleaseOf(InstallerRepo)
	win := update.Target{GOOS: "windows", GOARCH: "amd64"}
	bin := update.AssetName(InstallerCmd, win)
	return scriptHeaderPs1 + `$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$tag = (Invoke-RestMethod -Uri "https://api.github.com/repos/` + InstallerRepo + `/releases/latest").tag_name
$base = "` + githubURL + InstallerRepo + `/releases/download/$tag"
$bin = "` + bin + `"
$work = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null
try {
    Write-Host "Downloading $bin $tag..."
    $binPath = Join-Path $work $bin
    $sums = Join-Path $work "` + update.ChecksumsAsset + `"
    $bundle = Join-Path $work "` + update.ChecksumsBundleAsset + `"
    $cosign = Join-Path $work "cosign.exe"
    Invoke-WebRequest -Uri "$base/$bin" -OutFile $binPath
    Invoke-WebRequest -Uri "$base/` + update.ChecksumsAsset + `" -OutFile $sums
    Invoke-WebRequest -Uri "$base/` + update.ChecksumsBundleAsset + `" -OutFile $bundle
    Invoke-WebRequest -Uri "` + cosignRelease + CosignVersion + `/` + update.AssetName("cosign", win) + `" -OutFile $cosign
    if ((Get-FileHash $cosign -Algorithm SHA256).Hash.ToLower() -ne "` + cosignSHA256[win] + `") { throw "cosign does not match its pinned sha256" }

    & $cosign verify-blob --bundle $bundle --certificate-identity "` + signer.Identity("$tag") + `" --certificate-oidc-issuer ` + keyless.GitHubActionsIssuer + ` $sums
    if ($LASTEXITCODE -ne 0) { throw "the installer release is not signed by ` + InstallerRepo + `'s release workflow" }
    $want = Get-Content $sums | ForEach-Object { $f = $_ -split '\s+'; if ($f[1] -eq $bin) { $f[0] } }
    if (-not $want -or (Get-FileHash $binPath -Algorithm SHA256).Hash.ToLower() -ne $want) { throw "$bin does not match the signed checksums" }

    & $binPath @args
} finally {
    Remove-Item -Recurse -Force $work
}
`
}
