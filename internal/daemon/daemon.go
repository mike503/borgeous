// Package daemon runs `borgeous run` on a cron schedule without overlapping.
package daemon

import (
	"fmt"

	"github.com/mike503/borgeous/internal/config"
)

// Options control daemon mode.
type Options struct {
	DryRun  bool
	Verbose bool
}

// Run blocks and executes backups on cfg.Schedule. Not implemented yet.
func Run(cfg *config.Config, opts Options) error {
	if cfg.Schedule == "" {
		return fmt.Errorf("daemon: schedule is required in config")
	}
	_ = opts
	return fmt.Errorf("daemon: not implemented yet (schedule=%q)", cfg.Schedule)
}
