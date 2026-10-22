package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var githubShorthand = regexp.MustCompile(`^[\w.-]+/[\w.-]+$`)

func remoteURL(target string) (url, branch string, ok bool) {
	repo, branch := splitBranch(target)
	switch {
	case !isRemote(repo):
		return "", "", false
	case githubShorthand.MatchString(repo):
		return "https://github.com/" + repo + ".git", branch, true
	}
	return repo, branch, true
}

func splitBranch(target string) (repo, branch string) {
	at := strings.LastIndex(target, "@")
	if at <= 0 {
		return target, ""
	}
	repo, branch = target[:at], target[at+1:]
	if branch == "" || strings.Contains(branch, ":") || !isRemote(repo) {
		return target, ""
	}
	return repo, branch
}

func isRemote(target string) bool {
	if scheme, rest, ok := strings.Cut(target, "://"); ok {
		return scheme != "" && strings.Contains(rest, "/")
	}
	return strings.Contains(target, ":") || githubShorthand.MatchString(target)
}

func resolve(target string, progress io.Writer) (dir string, cleanup func(), err error) {
	noop := func() {}
	if _, err := os.Stat(target); err == nil {
		return target, noop, nil
	}
	if _, err := strconv.Atoi(target); err == nil {
		return "", noop, fmt.Errorf("%s: no such file or directory; to pass a number, write --top=%s or --dirs=%s", target, target, target)
	}
	url, branch, ok := remoteURL(target)
	if !ok {
		return "", noop, fmt.Errorf("%s: no such file or directory", target)
	}
	dir, err = os.MkdirTemp("", "loc-")
	if err != nil {
		return "", noop, err
	}
	cleanup = func() { os.RemoveAll(dir) }
	name := url
	if branch != "" {
		name += " at " + branch
	}
	fmt.Fprintln(progress, "loc: cloning", name)
	args := []string{"-c", "advice.detachedHead=false", "clone", "--quiet", "--depth", "1"}
	if branch != "" {
		args = append(args, "--branch", branch)
	}
	clone := exec.Command("git", append(args, url, dir)...)
	clone.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var gitErrors bytes.Buffer
	clone.Stderr = &gitErrors
	if err := clone.Run(); err != nil {
		cleanup()
		return "", noop, fmt.Errorf("cloning %s: %s", name, cloneError(gitErrors.String(), err))
	}
	return dir, cleanup, nil
}

func cloneError(gitErrors string, err error) string {
	for line := range strings.Lines(gitErrors) {
		if message, ok := strings.CutPrefix(line, "fatal: "); ok {
			return strings.TrimSpace(message)
		}
	}
	return err.Error()
}

func listFiles(target string, all bool) (root string, paths []string, err error) {
	if target, err = filepath.EvalSymlinks(target); err != nil {
		return "", nil, err
	}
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
		if errors.Is(err, fs.ErrPermission) {
			return nil
		}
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
