package installer

import "webtyp.com/update"

// The installer's own distribution: install.sh and install.ps1 download it from InstallerRepo's releases and run it
// only after cosign checks that InstallerRepo's release workflow signed its checksums (audit D19).
const (
	InstallerRepo = "webtyp/installer"
	InstallerCmd  = "webtyp-installer"
	CosignVersion = update.CosignVersion
)

const (
	scriptHeaderSh  = "# GENERATED FILE — do not edit manually.\n# Produced by webtyp.com/installer (InstallScriptSh) and kept in sync by a test.\n"
	scriptHeaderPs1 = "# GENERATED FILE — do not edit manually.\n# Produced by webtyp.com/installer (InstallScriptPs1) and kept in sync by a test.\n"
)

// InstallScriptSh is scripts/install.sh: Linux and macOS.
func InstallScriptSh() string {
	return update.InstallScriptSh(update.BootstrapScript{
		Repo:    InstallerRepo,
		Command: InstallerCmd,
		Header:  scriptHeaderSh,
	})
}

// InstallScriptPs1 is scripts/install.ps1: Windows (amd64; ARM64 runs it emulated).
func InstallScriptPs1() string {
	return update.InstallScriptPs1(update.BootstrapScript{
		Repo:    InstallerRepo,
		Command: InstallerCmd,
		Header:  scriptHeaderPs1,
	})
}
