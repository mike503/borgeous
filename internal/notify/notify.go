// Package notify runs the configured healthcheck command for run status.
package notify

import (
	"fmt"
	"os/exec"
	"strings"
)

// Status values substituted into :status.
const (
	StatusStarted   = "started"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
)

// Healthcheck runs a shell command template with :id and :status tokens.
// Example: curl -sS -o /dev/null "https://hc.example/report/:id/:status"
type Healthcheck struct {
	Command string
	RunID   string
}

// Start reports status=started.
func (h *Healthcheck) Start() error {
	return h.ping(StatusStarted)
}

// Success reports status=completed.
func (h *Healthcheck) Success() error {
	return h.ping(StatusCompleted)
}

// Fail reports status=failed.
func (h *Healthcheck) Fail() error {
	return h.ping(StatusFailed)
}

func (h *Healthcheck) ping(status string) error {
	if strings.TrimSpace(h.Command) == "" {
		return nil
	}
	cmdLine := substitute(h.Command, h.RunID, status)
	cmd := exec.Command("sh", "-c", cmdLine)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("healthcheck (%s): %w: %s", status, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func substitute(template, id, status string) string {
	s := strings.ReplaceAll(template, ":id", id)
	s = strings.ReplaceAll(s, ":status", status)
	return s
}
