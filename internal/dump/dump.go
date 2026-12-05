// Package dump creates MySQL/MariaDB/Postgres dumps for Borg archives.
package dump

import (
	"fmt"
	"path/filepath"

	"github.com/mike503/borgeous/internal/config"
)

// Result is one dumped database file.
type Result struct {
	Instance string
	Database string
	Path     string
}

// Dir returns state_dir/dumps/<instance>.
func Dir(stateDir, instance string) string {
	return filepath.Join(stateDir, "dumps", instance)
}

// FilePath returns state_dir/dumps/<instance>/<database>.sql.
func FilePath(stateDir, instance, database string) string {
	return filepath.Join(Dir(stateDir, instance), database+".sql")
}

// Plan describes dump work for one config (not yet executed).
type Plan struct {
	HostRoot string
	StateDir string
	Items    []config.Database
}

// NewPlan builds a dump plan from config.
func NewPlan(cfg *config.Config) Plan {
	return Plan{
		HostRoot: cfg.HostRoot,
		StateDir: cfg.StateDir,
		Items:    append([]config.Database(nil), cfg.Databases...),
	}
}

// TODO: implement MariaDB/MySQL three-pass dump and Postgres pg_dumpall/pg_dump.
// TODO: docker_container via docker exec; host_root via chroot.

// Unsupported returns an error until dump execution is implemented.
func (p Plan) Unsupported() error {
	if len(p.Items) == 0 {
		return nil
	}
	return fmt.Errorf("database dumps not implemented yet (%d instance(s))", len(p.Items))
}
