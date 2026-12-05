package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadSimple(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	pass := filepath.Join(dir, "passphrase")
	if err := os.WriteFile(pass, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	body := `
name: web1
passphrase_file: ./passphrase
sources: [/etc, /root]
repositories:
  - label: vault
    path: ssh://borg0@example.net:9222/./repo
databases:
  - name: main
    type: mariadb
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if cfg.Name != "web1" {
		t.Errorf("Name=%q", cfg.Name)
	}
	if cfg.PassphraseFile != pass {
		t.Errorf("PassphraseFile=%q want %q", cfg.PassphraseFile, pass)
	}
	if !*cfg.OneFileSystem {
		t.Error("OneFileSystem default want true")
	}
	if cfg.Compression != "auto,zstd" {
		t.Errorf("Compression=%q", cfg.Compression)
	}
}

func TestUnknownKeyRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	body := `
name: web1
passphrase: x
sources: [/etc]
repositories:
  - label: a
    path: /tmp/repo
extra_thing: nope
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected unknown key error")
	}
}

func TestEnvExpansion(t *testing.T) {
	t.Setenv("BORGEOUS_TEST_HOST", "db.example")
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	body := `
name: web1
passphrase: x
sources: [/etc]
repositories:
  - label: a
    path: ssh://${BORGEOUS_TEST_HOST}/./repo
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Repositories[0].Path != "ssh://db.example/./repo" {
		t.Errorf("path=%q", cfg.Repositories[0].Path)
	}
}

func TestMergedDefaults(t *testing.T) {
	cfg := &Config{
		DatabaseDefaults: &DatabaseDefaults{
			DumpOptions:   []string{"--hex-blob"},
			SkipDatabases: []string{"test_*"},
		},
	}
	d := Database{
		DumpOptions:   []string{"--quick"},
		SkipDatabases: []string{"scratch"},
	}
	opts := cfg.MergedDumpOptions(d)
	if len(opts) != 2 || opts[0] != "--hex-blob" || opts[1] != "--quick" {
		t.Errorf("dump options=%v", opts)
	}
	skips := cfg.MergedSkipDatabases(d)
	if len(skips) != 2 || skips[0] != "test_*" || skips[1] != "scratch" {
		t.Errorf("skip databases=%v", skips)
	}
}

func TestParseDuration(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"1d", 24 * time.Hour},
		{"4w", 28 * 24 * time.Hour},
		{"12h", 12 * time.Hour},
	}
	for _, tc := range cases {
		got, err := ParseDuration(tc.in)
		if err != nil {
			t.Errorf("%s: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: got %v want %v", tc.in, got, tc.want)
		}
	}
}

func TestResolvePathEnv(t *testing.T) {
	t.Setenv("BORGEOUS_CONFIG", "/etc/borgeous/config.yml")
	got, err := ResolvePath("")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/etc/borgeous/config.yml" {
		t.Errorf("got %q", got)
	}
}
