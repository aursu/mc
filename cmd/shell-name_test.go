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
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
)

// fakeProc points procRoot at a temporary process table holding one
// process, pid, with the given comm, or no process when comm is "".
func fakeProc(t *testing.T, pid int, comm string) {
	t.Helper()
	root := t.TempDir()
	if comm != "" {
		dir := filepath.Join(root, strconv.Itoa(pid))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "comm"), []byte(comm+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	saved := procRoot
	procRoot = root
	t.Cleanup(func() { procRoot = saved })
}

func TestParentProcessNameFromProc(t *testing.T) {
	fakeProc(t, 4242, "bash")
	t.Setenv("PATH", "") // no ps: the answer must come from the process table
	if got := parentProcessName(4242); got != "bash" {
		t.Fatalf("parentProcessName(4242) = %q, want %q", got, "bash")
	}
}

func TestParentProcessNameNoParent(t *testing.T) {
	fakeProc(t, 4242, "bash")
	// A process started by a container runtime sees parent pid 0.
	if got := parentProcessName(0); got != "" {
		t.Fatalf("parentProcessName(0) = %q, want empty", got)
	}
}

func TestGetShellName(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("getShellName does not look at the parent on Windows")
	}
	ppid := os.Getppid()

	t.Run("SHELL set", func(t *testing.T) {
		t.Setenv("SHELL", "/usr/bin/zsh")
		if name, fromEnv := getShellName(); name != "zsh" || !fromEnv {
			t.Fatalf("getShellName() = %q, %v, want %q, true", name, fromEnv, "zsh")
		}
	})

	t.Run("parent from the process table, no ps", func(t *testing.T) {
		t.Setenv("SHELL", "")
		t.Setenv("PATH", "")
		fakeProc(t, ppid, "Bash")
		if name, fromEnv := getShellName(); name != "bash" || fromEnv {
			t.Fatalf("getShellName() = %q, %v, want %q, false", name, fromEnv, "bash")
		}
	})

	// The release image has no SHELL and no ps; mc started by "docker exec"
	// has a parent outside the container. The answer is empty, and the
	// process must not exit (it did, through fatalIf).
	t.Run("nothing names the parent", func(t *testing.T) {
		t.Setenv("SHELL", "")
		t.Setenv("PATH", "")
		fakeProc(t, ppid, "")
		if name, fromEnv := getShellName(); name != "" || fromEnv {
			t.Fatalf("getShellName() = %q, %v, want empty, false", name, fromEnv)
		}
	})
}
