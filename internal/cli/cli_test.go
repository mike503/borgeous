package cli

import "testing"

func TestSplitArgs(t *testing.T) {
	cases := []struct {
		name         string
		args         []string
		wantCmd      string
		wantFlagArgs []string
		wantCmdArgs  []string
	}{
		{
			name:         "flags before command",
			args:         []string{"--config", "/tmp/c.yml", "-v", "validate"},
			wantCmd:      "validate",
			wantFlagArgs: []string{"--config", "/tmp/c.yml", "-v"},
		},
		{
			name:         "flags after command",
			args:         []string{"validate", "--config", "/tmp/c.yml", "-v"},
			wantCmd:      "validate",
			wantFlagArgs: []string{"--config", "/tmp/c.yml", "-v"},
		},
		{
			name:         "equals form",
			args:         []string{"--config=/tmp/c.yml", "run", "--dry-run"},
			wantCmd:      "run",
			wantFlagArgs: []string{"--config=/tmp/c.yml", "--dry-run"},
		},
		{
			name:         "borg pass-through",
			args:         []string{"-v", "borg", "vault", "--", "list", "::"},
			wantCmd:      "borg",
			wantFlagArgs: []string{"-v"},
			wantCmdArgs:  []string{"vault", "--", "list", "::"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd, flagArgs, cmdArgs := splitArgs(tc.args)
			if cmd != tc.wantCmd {
				t.Errorf("cmd=%q want %q", cmd, tc.wantCmd)
			}
			if !stringSliceEq(flagArgs, tc.wantFlagArgs) {
				t.Errorf("flagArgs=%v want %v", flagArgs, tc.wantFlagArgs)
			}
			if !stringSliceEq(cmdArgs, tc.wantCmdArgs) {
				t.Errorf("cmdArgs=%v want %v", cmdArgs, tc.wantCmdArgs)
			}
		})
	}
}

func stringSliceEq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
