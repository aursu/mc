// Copyright (c) 2015-2026 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/minio/cli"
)

// writeCounter keeps what is written and counts the Write calls.
type writeCounter struct {
	bytes.Buffer
	writes int
}

func (w *writeCounter) Write(p []byte) (int, error) {
	w.writes++
	return w.Buffer.Write(p)
}

// runMC runs the mc application with args and returns its output.
func runMC(t *testing.T, args ...string) *writeCounter {
	t.Helper()
	app := registerApp("mc")
	out := &writeCounter{}
	app.Writer = out
	if err := app.Run(append([]string{"mc"}, args...)); err != nil {
		t.Fatalf("mc %v: %v", args, err)
	}
	return out
}

// oldVersionOutput is what --version printed before it became one line,
// built the way it was: four Fprintf calls.
func oldVersionOutput() string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s version %s (commit-id=%s)\n", "mc", ReleaseTag, CommitID)
	fmt.Fprintf(&b, "Runtime: %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(&b, "Copyright (c) 2015-%s MinIO, Inc.\n", CopyrightYear)
	fmt.Fprintf(&b, "License GNU AGPLv3 <https://www.gnu.org/licenses/agpl-3.0.html>\n")
	return b.String()
}

func TestVersionOutput(t *testing.T) {
	oneLine := "mc version " + ReleaseTag + " (commit-id=" + CommitID + "); " +
		runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"
	twoLines := "mc version " + ReleaseTag + " (commit-id=" + CommitID + ")\n" +
		"Runtime: " + runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"
	copyright := "Copyright (c) 2015-" + CopyrightYear + " MinIO, Inc.\n" +
		"License GNU AGPLv3 <https://www.gnu.org/licenses/agpl-3.0.html>\n"
	cfg := t.TempDir() // the application's Before runs for flags it handles itself

	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"version", []string{"--version"}, oneLine},
		{"v", []string{"-v"}, oneLine},
		{"version then copyright", []string{"--version", "--copyright"}, oneLine + copyright},
		{"copyright then v", []string{"--copyright", "-v"}, oneLine + copyright},
		{"vv", []string{"--config-dir", cfg, "-vv"}, twoLines},
		{"vvv", []string{"--config-dir", cfg, "-vvv"}, twoLines + copyright},
		{"vv copyright", []string{"--config-dir", cfg, "-vv", "--copyright"}, twoLines + copyright},
		{"vvv is the old --version", []string{"--config-dir", cfg, "-vvv"}, oldVersionOutput()},
		{"copyright alone", []string{"--config-dir", cfg, "--copyright"}, copyright},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := runMC(t, tc.args...)
			if got := out.String(); got != tc.want {
				t.Fatalf("mc %v printed\n%q\nwant\n%q", tc.args, got, tc.want)
			}
			// One write: a reader that stops after the first line leaves the
			// writer nothing more to write into a closed pipe.
			if out.writes != 1 {
				t.Fatalf("mc %v wrote %d times, want 1", tc.args, out.writes)
			}
		})
	}
}

// TestVersionFlagsWithCommand: a version flag (-v and --version included)
// with a command or an unknown word is refused before the command runs
// (fork notes 19, 20). The alias command's action is replaced by a
// recorder.
func TestVersionFlagsWithCommand(t *testing.T) {
	cfg := t.TempDir()
	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string // a substring of Run's error
	}{
		{"vv with unknown", []string{"--config-dir", cfg, "-vv", "bogus"}, "take no command"},
		{"vvv with alias", []string{"--config-dir", cfg, "-vvv", "alias", "list"}, "take no command"},
		{"copyright with alias", []string{"--config-dir", cfg, "--copyright", "alias", "list"}, "take no command"},
		{"v with alias", []string{"--config-dir", cfg, "-v", "alias", "list"}, "take no command"},
		{"version with unknown", []string{"--config-dir", cfg, "--version", "bogus"}, "take no command"},
		{"v and vv with alias", []string{"--config-dir", cfg, "-v", "-vv", "alias", "list"}, "take no command"},
		{"v and copyright with alias", []string{"--config-dir", cfg, "-v", "--copyright", "alias", "list"}, "take no command"},
		{"v and vvv with unknown", []string{"--config-dir", cfg, "-v", "-vvv", "bogus"}, "take no command"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := registerApp("mc")
			app.Writer = &writeCounter{}
			aliasRan := false
			for i := range app.Commands {
				if app.Commands[i].Name == "alias" {
					app.Commands[i].Action = func(*cli.Context) error { aliasRan = true; return nil }
					app.Commands[i].Subcommands = nil
				}
			}
			err := app.Run(append([]string{"mc"}, tc.args...))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("mc %v: error %v, want one containing %q", tc.args, err, tc.wantErr)
			}
			if aliasRan {
				t.Fatalf("mc %v: the alias command ran", tc.args)
			}
		})
	}
}

// TestVersionFlagsNeedNoConfig: the version flags print without migrating
// or creating mc's configuration (fork note 20), so they work with a
// read-only home. Before, -vv, -vvv and --copyright created it.
func TestVersionFlagsNeedNoConfig(t *testing.T) {
	for _, args := range [][]string{{"-v"}, {"--version"}, {"-vv"}, {"-vvv"}, {"--copyright"}, {"-v", "--copyright"}} {
		cfg := filepath.Join(t.TempDir(), "mc-config")
		out := runMC(t, append([]string{"--config-dir", cfg}, args...)...)
		if out.Len() == 0 {
			t.Fatalf("mc %v printed nothing", args)
		}
		if _, err := os.Stat(cfg); !os.IsNotExist(err) {
			t.Fatalf("mc %v: the config directory %s exists (%v), want it not created", args, cfg, err)
		}
	}
}
