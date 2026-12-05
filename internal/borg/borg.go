// Package borg wraps the Borg backup CLI (1.4.x).
//
// The binary runs Borg; it does not reimplement archive formats or crypto.
package borg

import (
	"fmt"
	"os"
	"os/exec"
)

const (
	// DefaultChunkerParams is used for database archives (smaller chunks for churny dumps).
	DefaultChunkerParams = "buzhash,10,23,16,4095"

	// Encryption is the algorithm used by init.
	Encryption = "repokey-blake2"
)

// Env carries process environment for a single repository.
type Env struct {
	Repo              string
	Passphrase        string
	PassphraseCommand string
	SSHKey            string
	BaseDir           string // BORG_BASE_DIR
}

// Environ returns os.Environ()-style pairs for Borg.
func (e Env) Environ() []string {
	env := os.Environ()
	set := func(k, v string) {
		if v == "" {
			return
		}
		env = append(env, k+"="+v)
	}
	set("BORG_REPO", e.Repo)
	set("BORG_PASSPHRASE", e.Passphrase)
	set("BORG_PASSCOMMAND", e.PassphraseCommand)
	set("BORG_BASE_DIR", e.BaseDir)
	if e.SSHKey != "" {
		set("BORG_RSH", fmt.Sprintf("ssh -i %s -o IdentitiesOnly=yes", e.SSHKey))
	}
	// Never prompt in non-interactive runs.
	set("BORG_UNKNOWN_UNENCRYPTED_REPO_ACCESS_IS_OK", "yes")
	set("BORG_RELOCATED_REPO_ACCESS_IS_OK", "yes")
	return env
}

// Runner executes Borg commands.
type Runner struct {
	Bin    string // default: borg
	DryRun bool
	Env    Env
}

func (r *Runner) bin() string {
	if r.Bin != "" {
		return r.Bin
	}
	return "borg"
}

// Run executes borg with args. Exit code 1 is a warning (returned as WarnError);
// 2+ is a hard failure.
func (r *Runner) Run(args ...string) error {
	if r.DryRun {
		fmt.Fprintf(os.Stderr, "+ %s %v\n", r.bin(), args)
		return nil
	}
	cmd := exec.Command(r.bin(), args...)
	cmd.Env = r.Env.Environ()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err == nil {
		return nil
	}
	if ee, ok := err.(*exec.ExitError); ok {
		switch ee.ExitCode() {
		case 1:
			return &WarnError{Err: err}
		default:
			return fmt.Errorf("borg %v: %w", args, err)
		}
	}
	return err
}

// WarnError is Borg exit code 1 (warning, not hard failure).
type WarnError struct {
	Err error
}

func (w *WarnError) Error() string { return w.Err.Error() }
func (w *WarnError) Unwrap() error { return w.Err }

// IsWarning reports whether err is a Borg warning (exit 1).
func IsWarning(err error) bool {
	_, ok := err.(*WarnError)
	return ok
}
