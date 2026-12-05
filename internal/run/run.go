// Package run implements `borgeous run`: dumps → create → prune →
// compact → due checks → verify → notify.
package run

import (
	"fmt"

	"github.com/mike503/borgeous/internal/config"
)

// Options control a single run.
type Options struct {
	DryRun  bool
	Repo    string // optional label filter
	Verbose bool
}

// Execute is the main backup pipeline. Not implemented yet.
func Execute(cfg *config.Config, opts Options) error {
	_ = cfg
	_ = opts
	return fmt.Errorf("run: not implemented yet")
}
