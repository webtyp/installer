package installer

import (
	"os"

	"webtyp.com/update/keyless"
)

// Deps — all external operations behind interfaces for testability
type Deps struct {
	RunCmd     func(name string, args ...string) ([]byte, error)      // exec.Command
	Download   func(url string) ([]byte, error)                       // net/http GET
	WriteFile  func(path string, data []byte, perm os.FileMode) error // os.WriteFile
	RemoveFile func(path string) error                                // os.Remove
	LookPath   func(name string) (string, error)                      // exec.LookPath
	// VerifyRelease checks that bundle signs sums for signer at tag (keyless.Verify). Required by Binary mode.
	VerifyRelease func(sums, bundle []byte, signer keyless.Workflow, tag string) error
}
