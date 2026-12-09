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
	"runtime"
	"testing"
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

func TestVersionOutput(t *testing.T) {
	line := "mc version " + ReleaseTag + " (commit-id=" + CommitID + "); " +
		runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"
	copyright := "Copyright (c) 2015-" + CopyrightYear + " MinIO, Inc.\n" +
		"License GNU AGPLv3 <https://www.gnu.org/licenses/agpl-3.0.html>\n"

	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"version", []string{"--version"}, line},
		{"version then copyright", []string{"--version", "--copyright"}, line + copyright},
		{"copyright then version", []string{"--copyright", "--version"}, line + copyright},
		{"copyright alone", []string{"--config-dir", t.TempDir(), "--copyright"}, copyright},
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
