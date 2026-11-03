//go:build unix

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// This test fakes a slow git with a shell script and interrupts loc with
// SIGINT, so it only runs on Unix.
func TestRunInterruptedCloneLeavesNoTempFolder(t *testing.T) {
	origin := t.TempDir()
	writeFiles(t, origin, sampleFiles)
	git(t, origin, "init", "-q")
	git(t, origin, "add", ".")
	git(t, origin, "commit", "-q", "-m", "init")
	bins := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bins, "loc"), ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	slowGit := "#!/bin/sh\ncase \"$*\" in *clone*) sleep 1 ;; esac\nexec " + realGit + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bins, "git"), []byte(slowGit), 0o755); err != nil {
		t.Fatal(err)
	}

	for _, group := range []bool{true, false} {
		tmp := t.TempDir()
		cmd := exec.Command(filepath.Join(bins, "loc"), fileURL(origin))
		cmd.Env = append(os.Environ(), "TMPDIR="+tmp, "PATH="+bins+string(os.PathListSeparator)+os.Getenv("PATH"))
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(300 * time.Millisecond)
		pid := cmd.Process.Pid
		if group {
			pid = -pid
		}
		syscall.Kill(pid, syscall.SIGINT)
		cmd.Wait()
		if left, _ := filepath.Glob(filepath.Join(tmp, "loc-*")); len(left) > 0 {
			t.Errorf("interrupt (whole process group: %v) left %v behind", group, left)
		}
	}
}
