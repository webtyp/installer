package installer

import (
	_ "embed"
	"fmt"
	"os"
	"webtyp.com/update/keyless"
)

//go:embed go_version.conf
var GoVersion string

type Mode int

const (
	Script    Mode = iota // download + exec external script
	GoInstall             // go install source@version
	Binary                // download GitHub release
)

type Tool struct {
	Mode          Mode
	Name          string // binary name used to invoke the tool
	Label         string // human-readable display name (shown during install); defaults to Name
	Source        string // module path (GoInstall) or GitHub repo (Binary)
	ModuleVersion string // Go module version for go install (GoInstall only); defaults to "latest"
	Version       string // tool version to install and verify (e.g. TinyGo 0.40.1)
	VerifyBinary  string // binary to run for verification; defaults to Name if empty
	Required      bool   // true = always install; false = prompt user
	DependsOn     string // "" = no dependency; "git" = requires git installed first
	// Signer is the workflow whose keyless signature the release must carry (Binary only, required): a release
	// whose checksums it did not sign is never installed.
	Signer keyless.Workflow
}

// WebtypTool is the one declaration of the webtyp binary's distribution: the public repository its releases live in
// and the release workflow whose keyless signature they must carry. The self-update (webtyp.com/app) reads it too.
var WebtypTool = Tool{Mode: Binary, Name: "webtyp", Source: "https://github.com/webtyp/app", Version: "", Required: true,
	Signer: keyless.ReleaseOf("webtyp/core")}

var Tools = []Tool{
	{Mode: GoInstall, Name: "tinygoinstall", Label: "TinyGo", Source: "webtyp.com/tinygo/cmd/tinygoinstall", ModuleVersion: "v0.0.7", Version: "0.40.1", VerifyBinary: "tinygo", Required: true},
	WebtypTool,
}

type Installer struct{}

func New() *Installer {
	return &Installer{}
}

// InstallResult holds counts for the summary line.
type InstallResult struct {
	Installed int
	Failed    int
	Skipped   int
}

// InstallAll installs required tools + the optional tools at the given indices.
// Returns counts for summary output. On required tool failure, writes to stderr and exits.
func (ins *Installer) InstallAll(tools []Tool, selectedIdx []int, deps *Deps) InstallResult {
	// Build install list: required first, then selected optional
	var toInstall []Tool
	for _, t := range tools {
		if t.Required {
			toInstall = append(toInstall, t)
		}
	}
	for _, idx := range selectedIdx {
		toInstall = append(toInstall, tools[idx])
	}

	status := make(map[string]bool) // true = success
	var res InstallResult

	for _, t := range toInstall {
		if t.DependsOn != "" && !status[t.DependsOn] {
			fmt.Printf("⏭ %s — skipped (requires %s)\n", t.Name, t.DependsOn)
			status[t.Name] = false
			res.Skipped++
			continue
		}

		label := t.Label
		if label == "" {
			label = t.Name
		}
		err := RunWithSpinner(label, t.Version, func() error {
			var e error
			switch t.Mode {
			case GoInstall:
				e = ins.InstallGoInstall(t, deps)
			case Binary:
				e = ins.InstallBinary(t, deps)
			default:
				return fmt.Errorf("unknown mode")
			}
			if e != nil {
				return e
			}
			return ins.Verify(t, deps)
		})

		if err != nil {
			status[t.Name] = false
			res.Failed++
			if t.Required {
				fmt.Fprintf(os.Stderr, "FATAL: required tool %s failed: %v\n", t.Name, err)
				os.Exit(1)
			}
		} else {
			status[t.Name] = true
			res.Installed++
		}
	}

	return res
}
