package installer

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"webtyp.com/ghaction"
	"webtyp.com/gorelease"
)

// syncFile writes want to path and fails when it was different: the file is generated, never edited by hand.
func syncFile(t *testing.T, path, want string, mode os.FileMode) {
	t.Helper()
	got, _ := os.ReadFile(path)
	if string(got) == want {
		return
	}
	if err := os.WriteFile(path, []byte(want), mode); err != nil {
		t.Fatal(err)
	}
	t.Fatalf("%s was out of sync and has just been regenerated. Review the diff and commit it.", path)
}

// The installer is released by the one binary recipe (audit D17) and bootstrapped by scripts that verify it (D19).
func TestReleaseAndBootstrapScriptsAreInSync(t *testing.T) {
	w := gorelease.BinaryRelease{Commands: []string{InstallerCmd}}.Workflow()
	if changed, err := ghaction.SyncWorkflow(filepath.Join(".github", "workflows", "release.yml"), w); err != nil {
		t.Fatal(err)
	} else if changed {
		t.Fatal(".github/workflows/release.yml was out of sync and has just been regenerated. Review the diff and commit it.")
	}
	syncFile(t, filepath.Join("scripts", "install.sh"), InstallScriptSh(), 0o755)
	syncFile(t, filepath.Join("scripts", "install.ps1"), InstallScriptPs1(), 0o644)
}

func TestInstallScriptShParses(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}
	if out, err := exec.Command("bash", "-n", filepath.Join("scripts", "install.sh")).CombinedOutput(); err != nil {
		t.Fatalf("install.sh does not parse: %v\n%s", err, out)
	}
}
