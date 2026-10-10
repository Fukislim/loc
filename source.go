package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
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
	if _, err := strconv.Atoi(target); err == nil {
		return "", noop, fmt.Errorf("%s: no such file or directory; to pass a number, write --top=%s or --dirs=%s", target, target, target)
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

func listFiles(target string, all bool) (root string, paths []string, err error) {
	info, err := os.Stat(target)
	if err != nil {
		return "", nil, err
	}
	if !info.IsDir() {
		return filepath.Dir(target), []string{filepath.Base(target)}, nil
	}
	if all {
		paths, err = walkFiles(target, isGitDir)
		return target, paths, err
	}
	if !ignoredByGit(target) {
		if paths, err := gitFiles(target); err == nil {
			return target, paths, nil
		}
	}
	paths, err = walkFiles(target, isHidden)
	return target, paths, err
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
			files = append(files, filepath.FromSlash(name))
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
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			files = append(files, rel)
		}
		return nil
	})
	return files, err
}
