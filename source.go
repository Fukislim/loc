package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var githubShorthand = regexp.MustCompile(`^[\w.-]+/[\w.-]+$`)

func remoteURL(target string) (string, bool) {
	switch {
	case strings.Contains(target, ":"):
		return target, true
	case githubShorthand.MatchString(target):
		return "https://github.com/" + target + ".git", true
	}
	return "", false
}

func resolve(target string) (dir string, cleanup func(), err error) {
	noop := func() {}
	if _, err := os.Stat(target); err == nil {
		return target, noop, nil
	}
	url, ok := remoteURL(target)
	if !ok {
		return "", noop, fmt.Errorf("%s: no such file or directory", target)
	}
	dir, err = os.MkdirTemp("", "loc-")
	if err != nil {
		return "", noop, err
	}
	cleanup = func() { os.RemoveAll(dir) }
	clone := exec.Command("git", "clone", "--quiet", "--depth", "1", url, dir)
	clone.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	clone.Stderr = os.Stderr
	if err := clone.Run(); err != nil {
		cleanup()
		return "", noop, fmt.Errorf("cloning %s: %w", url, err)
	}
	return dir, cleanup, nil
}

func listFiles(root string, all bool) ([]string, error) {
	if all {
		return walkFiles(root, isGitDir)
	}
	if !ignoredByGit(root) {
		if files, err := gitFiles(root); err == nil {
			return files, nil
		}
	}
	return walkFiles(root, isHidden)
}

func isHidden(name string) bool {
	return strings.HasPrefix(name, ".")
}

func isGitDir(name string) bool {
	return name == ".git"
}

func ignoredByGit(root string) bool {
	return exec.Command("git", "-C", root, "check-ignore", "-q", ".").Run() == nil
}

func gitFiles(root string) ([]string, error) {
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return nil, err
	}
	var files []string
	for name := range strings.SplitSeq(string(out), "\x00") {
		if name != "" {
			files = append(files, filepath.Join(root, name))
		}
	}
	return files, nil
}

func walkFiles(root string, skip func(name string) bool) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		skipped := path != root && skip(entry.Name())
		switch {
		case skipped && entry.IsDir():
			return filepath.SkipDir
		case !skipped && entry.Type().IsRegular():
			files = append(files, path)
		}
		return nil
	})
	return files, err
}
