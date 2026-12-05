// Package cli implements the borgeous command-line interface.
package cli

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/mike503/borgeous/internal/config"
)

const usage = `borgeous — opinionated Borg backup wrapper

Usage:
  borgeous [flags] <command> [args]

Commands:
  run                 dumps, create, prune, compact, checks, verify, healthcheck
  init                borg init (repokey-blake2) on missing repos; prompt to export keys
  check               run borg check now
  verify              read-back sanity check (canary + dump trailers)
  daemon              run on schedule; never overlap runs
  validate            parse config, reject unknown keys, test repo/database access
  borg <repo> -- args pass-through with that repo's environment
  version             print version

Flags:
  --config PATH       config file (default: $BORGEOUS_CONFIG, then ~/.config/borgeous/config.yml)
  --dry-run           print actions without running them
  --repo LABEL        limit to one repository label
  -v, --verbose       verbose output
  -h, --help          show this help
`

// Version is set via -ldflags at build time.
var Version = "dev"

// Run parses args and dispatches a command. Returns a process exit code.
// Flags may appear before or after the command (except after `borg … --`).
func Run(args []string) int {
	cmd, flagArgs, cmdArgs := splitArgs(args)

	fs := flag.NewFlagSet("borgeous", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	configPath := fs.String("config", "", "path to config.yml")
	dryRun := fs.Bool("dry-run", false, "print actions without running them")
	repo := fs.String("repo", "", "limit to one repository label")
	verbose := fs.Bool("verbose", false, "verbose output")
	vShort := fs.Bool("v", false, "verbose output")
	help := fs.Bool("help", false, "show help")
	hShort := fs.Bool("h", false, "show help")

	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }

	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if *help || *hShort || cmd == "" || cmd == "help" || cmd == "--help" {
		if cmd == "" && !*help && !*hShort {
			fmt.Fprint(os.Stderr, usage)
			return 2
		}
		fmt.Fprint(os.Stdout, usage)
		return 0
	}

	opts := Options{
		ConfigPath: *configPath,
		DryRun:     *dryRun,
		Repo:       *repo,
		Verbose:    *verbose || *vShort,
	}

	switch cmd {
	case "version", "--version":
		fmt.Println(Version)
		return 0
	case "validate":
		return cmdValidate(opts)
	case "run":
		return cmdStub("run", opts, cmdArgs)
	case "init":
		return cmdStub("init", opts, cmdArgs)
	case "check":
		return cmdStub("check", opts, cmdArgs)
	case "verify":
		return cmdStub("verify", opts, cmdArgs)
	case "daemon":
		return cmdStub("daemon", opts, cmdArgs)
	case "borg":
		return cmdBorg(opts, cmdArgs)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", cmd, usage)
		return 2
	}
}

// splitArgs separates the subcommand from global flags.
// Everything after `borg <label> --` is left untouched for Borg.
func splitArgs(args []string) (cmd string, flagArgs, cmdArgs []string) {
	if len(args) == 0 {
		return "", nil, nil
	}
	// Special-case: borg pass-through keeps args after label/-- intact.
	for i, a := range args {
		if a == "borg" {
			flagArgs = append(flagArgs, args[:i]...)
			rest := args[i+1:]
			return "borg", flagArgs, rest
		}
	}
	for _, a := range args {
		if cmd == "" {
			if looksLikeFlagValue(flagArgs, a) || strings.HasPrefix(a, "-") {
				flagArgs = append(flagArgs, a)
				continue
			}
			cmd = a
			continue
		}
		// Flags after the command still count as global flags if they look like ours;
		// unknown dashed tokens go to cmdArgs.
		if isGlobalFlag(a) || looksLikeFlagValue(flagArgs, a) {
			flagArgs = append(flagArgs, a)
			continue
		}
		cmdArgs = append(cmdArgs, a)
	}
	return cmd, flagArgs, cmdArgs
}

func isGlobalFlag(a string) bool {
	switch a {
	case "-h", "--help", "-v", "--verbose", "--dry-run", "--config", "--repo":
		return true
	}
	return strings.HasPrefix(a, "--config=") || strings.HasPrefix(a, "--repo=")
}

func looksLikeFlagValue(flagArgs []string, a string) bool {
	if strings.HasPrefix(a, "-") {
		return false
	}
	if len(flagArgs) == 0 {
		return false
	}
	last := flagArgs[len(flagArgs)-1]
	return last == "--config" || last == "--repo"
}

// Options are global CLI flags shared by commands.
type Options struct {
	ConfigPath string
	DryRun     bool
	Repo       string
	Verbose    bool
}

func loadConfig(opts Options) (*config.Config, string, error) {
	path, err := config.ResolvePath(opts.ConfigPath)
	if err != nil {
		return nil, "", err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, path, err
	}
	return cfg, path, nil
}

func cmdValidate(opts Options) int {
	cfg, path, err := loadConfig(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "validate: %v\n", err)
		return 1
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "validate: %v\n", err)
		return 1
	}
	fmt.Printf("ok: %s (%d repos, %d databases)\n", path, len(cfg.Repositories), len(cfg.Databases))
	if opts.Verbose {
		fmt.Printf("  name=%s host_root=%s state_dir=%s\n", cfg.Name, cfg.HostRoot, cfg.StateDir)
	}
	// TODO: live repo and database connectivity checks.
	return 0
}

func cmdBorg(opts Options, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: borgeous borg <repo-label> -- <borg-args>")
		return 2
	}
	label := args[0]
	borgArgs := args[1:]
	if len(borgArgs) > 0 && borgArgs[0] == "--" {
		borgArgs = borgArgs[1:]
	}
	cfg, _, err := loadConfig(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "borg: %v\n", err)
		return 1
	}
	repo, err := cfg.RepoByLabel(label)
	if err != nil {
		fmt.Fprintf(os.Stderr, "borg: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "TODO: borg pass-through for %s (%s) — args: %s\n",
		repo.Label, repo.Path, strings.Join(borgArgs, " "))
	return 1
}

func cmdStub(name string, opts Options, _ []string) int {
	cfg, path, err := loadConfig(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "TODO: %s not implemented yet (config=%s name=%s dry-run=%v repo=%q)\n",
		name, path, cfg.Name, opts.DryRun, opts.Repo)
	return 1
}
