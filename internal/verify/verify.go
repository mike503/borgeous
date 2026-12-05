// Package verify performs read-back sanity checks (canary + dump trailers).
package verify

import (
	"fmt"

	"github.com/mike503/borgeous/internal/config"
)

// Options control verify.
type Options struct {
	DryRun  bool
	Repo    string
	Verbose bool
}

// Execute extracts the newest archives and checks canary/dump completion markers.
func Execute(cfg *config.Config, opts Options) error {
	_ = cfg
	_ = opts
	return fmt.Errorf("verify: not implemented yet")
}
