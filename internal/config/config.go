// Package config loads and validates borgeous config.yml files.
package config

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the top-level borgeous configuration.
type Config struct {
	Name              string            `yaml:"name"`
	HostRoot          string            `yaml:"host_root"`
	StateDir          string            `yaml:"state_dir"`
	Passphrase        string            `yaml:"passphrase"`
	PassphraseFile    string            `yaml:"passphrase_file"`
	PassphraseCommand string            `yaml:"passphrase_command"`
	Sources           []string          `yaml:"sources"`
	Exclude           []string          `yaml:"exclude"`
	ExcludeFrom       []string          `yaml:"exclude_from"`
	OneFileSystem     *bool             `yaml:"one_file_system"`
	Compression       string            `yaml:"compression"`
	Repositories      []Repository      `yaml:"repositories"`
	Retention         *Retention        `yaml:"retention"`
	DatabaseDefaults  *DatabaseDefaults `yaml:"database_defaults"`
	Databases        []Database        `yaml:"databases"`
	Checks           Checks            `yaml:"checks"`
	Verify           Verify            `yaml:"verify"`
	Schedule         string            `yaml:"schedule"`
	Healthcheck      string            `yaml:"healthcheck"` // command; :id and :status tokens

	// ConfigDir is the directory containing the config file (set on load).
	ConfigDir string `yaml:"-"`
}

// Repository is a Borg remote or local repository.
type Repository struct {
	Label      string     `yaml:"label"`
	Path       string     `yaml:"path"`
	SSHKey     string     `yaml:"ssh_key"`
	AppendOnly bool       `yaml:"append_only"`
	Retention  *Retention `yaml:"retention"`
	// Per-repo passphrase overrides (optional).
	Passphrase        string `yaml:"passphrase"`
	PassphraseFile    string `yaml:"passphrase_file"`
	PassphraseCommand string `yaml:"passphrase_command"`
}

// Retention holds Borg prune keep-* counts.
type Retention struct {
	Daily   *int `yaml:"daily"`
	Weekly  *int `yaml:"weekly"`
	Monthly *int `yaml:"monthly"`
	Yearly  *int `yaml:"yearly"`
}

// DatabaseDefaults are prepended onto each database instance's lists.
type DatabaseDefaults struct {
	DumpOptions   []string `yaml:"dump_options"`
	SkipDatabases []string `yaml:"skip_databases"`
}

// Database describes one database server/instance to dump.
type Database struct {
	Name            string   `yaml:"name"`
	Type            string   `yaml:"type"` // mariadb | mysql | postgres
	Host            string   `yaml:"host"`
	Port            int      `yaml:"port"`
	Socket          string   `yaml:"socket"`
	User            string   `yaml:"user"`
	Password        string   `yaml:"password"`
	PasswordFile    string   `yaml:"password_file"`
	PasswordEnv     string   `yaml:"password_env"`
	DockerContainer string   `yaml:"docker_container"`
	RunAs           string   `yaml:"run_as"`
	DumpOptions     []string `yaml:"dump_options"`
	SkipDatabases   []string `yaml:"skip_databases"`
	SkipTables      []string `yaml:"skip_tables"`
	SkipTableData   []string `yaml:"skip_table_data"`
}

// Checks schedule borg check operations.
type Checks struct {
	Repository CheckSpec `yaml:"repository"`
	Archives   CheckSpec `yaml:"archives"`
}

// CheckSpec is a due interval (and optional borg check flags).
type CheckSpec struct {
	Every string `yaml:"every"` // e.g. 4w, 8w, 1d
	Last  *int   `yaml:"last"`
}

// Verify is the read-back sanity check schedule and scope.
type Verify struct {
	Every  string `yaml:"every"`
	Canary *bool  `yaml:"canary"`
	Dumps  *bool  `yaml:"dumps"`
}

// knownTopKeys are the only allowed top-level YAML keys (unknown → error).
var knownTopKeys = map[string]struct{}{
	"name": {}, "host_root": {}, "state_dir": {},
	"passphrase": {}, "passphrase_file": {}, "passphrase_command": {},
	"sources": {}, "exclude": {}, "exclude_from": {},
	"one_file_system": {}, "compression": {},
	"repositories": {}, "retention": {},
	"database_defaults": {}, "databases": {},
	"checks": {}, "verify": {},
	"schedule": {}, "healthcheck": {},
}

// ResolvePath picks the config file path from flag, env, or default location.
func ResolvePath(explicit string) (string, error) {
	if explicit != "" {
		return filepath.Clean(explicit), nil
	}
	if v := os.Getenv("BORGEOUS_CONFIG"); v != "" {
		return filepath.Clean(v), nil
	}
	home, err := homeDir()
	if err != nil {
		return "", fmt.Errorf("resolve config path: %w", err)
	}
	return filepath.Join(home, ".config", "borgeous", "config.yml"), nil
}

func homeDir() (string, error) {
	if h := os.Getenv("HOME"); h != "" {
		return h, nil
	}
	u, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("HOME unset and cannot resolve current user: %w", err)
	}
	if u.HomeDir == "" {
		return "", fmt.Errorf("HOME unset and current user has no home directory")
	}
	return u.HomeDir, nil
}

// Load reads and parses a config file. Relative paths resolve from the config directory.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	expanded := expandEnv(string(data))

	var raw map[string]yaml.Node
	if err := yaml.Unmarshal([]byte(expanded), &raw); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	for key := range raw {
		if _, ok := knownTopKeys[key]; !ok {
			return nil, fmt.Errorf("unknown config key: %s", key)
		}
	}

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	cfg.ConfigDir = filepath.Dir(abs)
	cfg.applyDefaults()
	cfg.resolvePaths()
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.HostRoot == "" {
		c.HostRoot = "/"
	}
	if v := os.Getenv("BORGEOUS_HOST_ROOT"); v != "" {
		c.HostRoot = v
	}
	if c.StateDir == "" {
		c.StateDir = "./state"
	}
	if c.Compression == "" {
		c.Compression = "auto,zstd"
	}
	if c.OneFileSystem == nil {
		t := true
		c.OneFileSystem = &t
	}
	if c.Verify.Canary == nil {
		t := true
		c.Verify.Canary = &t
	}
	if c.Verify.Dumps == nil {
		t := true
		c.Verify.Dumps = &t
	}
}

func (c *Config) resolvePaths() {
	c.StateDir = c.resolve(c.StateDir)
	c.PassphraseFile = c.resolve(c.PassphraseFile)
	for i := range c.ExcludeFrom {
		c.ExcludeFrom[i] = c.resolve(c.ExcludeFrom[i])
	}
	for i := range c.Repositories {
		r := &c.Repositories[i]
		r.SSHKey = c.resolve(r.SSHKey)
		r.PassphraseFile = c.resolve(r.PassphraseFile)
	}
	for i := range c.Databases {
		d := &c.Databases[i]
		d.PasswordFile = c.resolve(d.PasswordFile)
	}
}

func (c *Config) resolve(p string) string {
	if p == "" || filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(c.ConfigDir, p)
}

// Validate checks required fields and basic consistency (no live I/O).
func (c *Config) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("name is required")
	}
	if len(c.Sources) == 0 && len(c.Databases) == 0 {
		return fmt.Errorf("at least one of sources or databases is required")
	}
	if len(c.Repositories) == 0 {
		return fmt.Errorf("repositories: at least one is required")
	}
	if c.Passphrase == "" && c.PassphraseFile == "" && c.PassphraseCommand == "" {
		// Per-repo passphrase may still cover it.
		for _, r := range c.Repositories {
			if r.Passphrase == "" && r.PassphraseFile == "" && r.PassphraseCommand == "" {
				return fmt.Errorf("passphrase, passphrase_file, or passphrase_command is required (global or per repo %q)", r.Label)
			}
		}
	}
	labels := map[string]struct{}{}
	for i, r := range c.Repositories {
		if r.Label == "" {
			return fmt.Errorf("repositories[%d]: label is required", i)
		}
		if r.Path == "" {
			return fmt.Errorf("repositories[%d] (%s): path is required", i, r.Label)
		}
		if _, dup := labels[r.Label]; dup {
			return fmt.Errorf("repositories: duplicate label %q", r.Label)
		}
		labels[r.Label] = struct{}{}
	}
	dbNames := map[string]struct{}{}
	for i, d := range c.Databases {
		if d.Name == "" {
			return fmt.Errorf("databases[%d]: name is required", i)
		}
		switch d.Type {
		case "mariadb", "mysql", "postgres":
		case "":
			return fmt.Errorf("databases[%d] (%s): type is required", i, d.Name)
		default:
			return fmt.Errorf("databases[%d] (%s): type must be mariadb, mysql, or postgres", i, d.Name)
		}
		if _, dup := dbNames[d.Name]; dup {
			return fmt.Errorf("databases: duplicate name %q", d.Name)
		}
		dbNames[d.Name] = struct{}{}
	}
	for _, every := range []struct {
		name string
		val  string
	}{
		{"checks.repository.every", c.Checks.Repository.Every},
		{"checks.archives.every", c.Checks.Archives.Every},
		{"verify.every", c.Verify.Every},
	} {
		if every.val == "" {
			continue
		}
		if _, err := ParseDuration(every.val); err != nil {
			return fmt.Errorf("%s: %w", every.name, err)
		}
	}
	return nil
}

// RepoByLabel returns the repository with the given label.
func (c *Config) RepoByLabel(label string) (*Repository, error) {
	for i := range c.Repositories {
		if c.Repositories[i].Label == label {
			return &c.Repositories[i], nil
		}
	}
	return nil, fmt.Errorf("unknown repository label %q", label)
}

// MergedSkipDatabases returns defaults + instance skip_databases.
func (c *Config) MergedSkipDatabases(d Database) []string {
	var out []string
	if c.DatabaseDefaults != nil {
		out = append(out, c.DatabaseDefaults.SkipDatabases...)
	}
	return append(out, d.SkipDatabases...)
}

// MergedDumpOptions returns defaults + instance dump_options.
func (c *Config) MergedDumpOptions(d Database) []string {
	var out []string
	if c.DatabaseDefaults != nil {
		out = append(out, c.DatabaseDefaults.DumpOptions...)
	}
	return append(out, d.DumpOptions...)
}

var envPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func expandEnv(s string) string {
	return envPattern.ReplaceAllStringFunc(s, func(m string) string {
		name := envPattern.FindStringSubmatch(m)[1]
		if v, ok := os.LookupEnv(name); ok {
			return v
		}
		return m
	})
}

// ParseDuration parses compact durations like 1d, 4w, 8w, 12h.
func ParseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	if d, err := time.ParseDuration(s); err == nil {
		return d, nil
	}
	var n int
	var unit rune
	if _, err := fmt.Sscanf(s, "%d%c", &n, &unit); err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid duration %q (want e.g. 1d, 4w, 12h)", s)
	}
	switch unit {
	case 'h':
		return time.Duration(n) * time.Hour, nil
	case 'd':
		return time.Duration(n) * 24 * time.Hour, nil
	case 'w':
		return time.Duration(n) * 7 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("invalid duration unit in %q (use h, d, or w)", s)
	}
}
