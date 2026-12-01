# GENERATED FILE — do not edit manually.
# Produced by webtyp.com/installer (InstallScriptPs1) and kept in sync by a test.
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$tag = (Invoke-RestMethod -Uri "https://api.github.com/repos/webtyp/installer/releases/latest").tag_name
$base = "https://github.com/webtyp/installer/releases/download/$tag"
$bin = "webtyp-installer-windows-amd64.exe"
$work = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null
try {
    Write-Host "Downloading $bin $tag..."
    $binPath = Join-Path $work $bin
    $sums = Join-Path $work "checksums.txt"
    $bundle = Join-Path $work "checksums.txt.sigstore.json"
    $cosign = Join-Path $work "cosign.exe"
    Invoke-WebRequest -Uri "$base/$bin" -OutFile $binPath
    Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile $sums
    Invoke-WebRequest -Uri "$base/checksums.txt.sigstore.json" -OutFile $bundle
    Invoke-WebRequest -Uri "https://github.com/sigstore/cosign/releases/download/v3.1.6/cosign-windows-amd64.exe" -OutFile $cosign
    if ((Get-FileHash $cosign -Algorithm SHA256).Hash.ToLower() -ne "0a5abb35f16b18266d6f3991cb69f8933c4449c1eafb475ae57bde554b273ddf") { throw "cosign does not match its pinned sha256" }

    & $cosign verify-blob --bundle $bundle --certificate-identity "https://github.com/webtyp/installer/.github/workflows/release.yml@refs/tags/$tag" --certificate-oidc-issuer https://token.actions.githubusercontent.com $sums
    if ($LASTEXITCODE -ne 0) { throw "the installer release is not signed by webtyp/installer's release workflow" }
    $want = Get-Content $sums | ForEach-Object { $f = $_ -split '\s+'; if ($f[1] -eq $bin) { $f[0] } }
    if (-not $want -or (Get-FileHash $binPath -Algorithm SHA256).Hash.ToLower() -ne $want) { throw "$bin does not match the signed checksums" }

    & $binPath @args
} finally {
    Remove-Item -Recurse -Force $work
}
