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
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type ignoreMode int

const (
	ignoreNone ignoreMode = iota
	ignoreGit
	ignoreGitNoFile
	ignoreWalk
	ignoreAll
)

type fileList struct {
	root         string
	paths        []string
	mode         ignoreMode
	inGit        bool
	regularKnown bool
}

var (
	defaultIgnoredDirs      = []string{"node_modules", ".venv", "venv"}
	defaultIgnoredDirBytes  = [][]byte{[]byte("node_modules"), []byte(".venv"), []byte("venv")}
	gitignoreNameBytes      = []byte(".gitignore")
	githubShorthand         = regexp.MustCompile(`^[\w.-]+/[\w.-]+$`)
)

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
	if strings.HasPrefix(target, "-") {
		return false
	}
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
		args = append(args, "--branch="+branch)
	}
	clone := exec.Command("git", append(args, "--", url, dir)...)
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

func hasGitDir(dir string) bool {
	if os.Getenv("GIT_DIR") != "" || os.Getenv("GIT_WORK_TREE") != "" {
		return true
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

func listFiles(target string, all bool) (fileList, error) {
	var err error
	if target, err = filepath.EvalSymlinks(target); err != nil {
		return fileList{}, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return fileList{}, err
	}
	if !info.IsDir() {
		root := filepath.Dir(target)
		return fileList{
			root:  root,
			paths: []string{filepath.Base(target)},
			mode:  ignoreNone,
			inGit: hasGitDir(root),
		}, nil
	}
	inGit := hasGitDir(target)
	if all {
		paths, err := walkFiles(target, isGitDir)
		return fileList{root: target, paths: paths, mode: ignoreAll, inGit: inGit, regularKnown: true}, err
	}
	if inGit {
		var ignored bool
		var paths, gitignores []string
		var gitErr error
		var wg sync.WaitGroup
		wg.Go(func() { ignored = ignoredByGit(target) })
		wg.Go(func() { paths, gitignores, gitErr = gitFiles(target) })
		wg.Wait()
		if !ignored && gitErr == nil {
			mode := ignoreGitNoFile
			if hasGitignore(target, gitignores) {
				mode = ignoreGit
			}
			return fileList{root: target, paths: paths, mode: mode, inGit: true}, nil
		}
		paths, err := walkFiles(target, isDefaultIgnored)
		return fileList{root: target, paths: paths, mode: ignoreWalk, inGit: ignored, regularKnown: true}, err
	}
	paths, err := walkFiles(target, isDefaultIgnored)
	return fileList{root: target, paths: paths, mode: ignoreWalk, inGit: false, regularKnown: true}, err
}

func isHidden(name string) bool {
	return strings.HasPrefix(name, ".")
}

func isDefaultIgnored(name string) bool {
	return isHidden(name) || slices.Contains(defaultIgnoredDirs, name)
}

func hasDefaultIgnoredDirBytes(slashed []byte) bool {
	for {
		i := bytes.IndexByte(slashed, '/')
		if i < 0 {
			return false
		}
		dir := slashed[:i]
		for _, ignored := range defaultIgnoredDirBytes {
			if bytes.Equal(dir, ignored) {
				return true
			}
		}
		slashed = slashed[i+1:]
	}
}

func isExistingFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func hasGitignore(root string, gitignores []string) bool {
	for dir := root; ; {
		if isExistingFile(filepath.Join(dir, ".gitignore")) {
			return true
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return slices.ContainsFunc(gitignores, func(p string) bool {
		return isExistingFile(filepath.Join(root, p))
	})
}

func isGitDir(name string) bool {
	return name == ".git"
}

func ignoredByGit(root string) bool {
	return exec.Command("git", "-C", root, "check-ignore", "-q", ".").Run() == nil
}

func detectBaseBytes(base []byte) bool {
	if _, ok := byFilename[string(base)]; ok {
		return true
	}
	dot := bytes.LastIndexByte(base, '.')
	if dot < 0 {
		return false
	}
	ext := base[dot:]
	var lower [16]byte
	if len(ext) <= len(lower) {
		for i, c := range ext {
			lower[i] = toLowerASCII(c)
		}
		_, ok := byExtension[string(lower[:len(ext)])]
		return ok
	}
	_, ok := byExtension[strings.ToLower(string(ext))]
	return ok
}

func gitFiles(root string) (files, gitignores []string, err error) {
	args := []string{"-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard"}
	for _, dir := range defaultIgnoredDirs {
		args = append(args, "--exclude="+dir+"/")
	}
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, nil, err
	}
	files = make([]string, 0, bytes.Count(out, []byte{0}))
	for rest := out; len(rest) > 0; {
		var entry []byte
		if i := bytes.IndexByte(rest, 0); i >= 0 {
			entry, rest = rest[:i], rest[i+1:]
		} else {
			entry, rest = rest, nil
		}
		if len(entry) == 0 || hasDefaultIgnoredDirBytes(entry) {
			continue
		}
		base := entry
		if slash := bytes.LastIndexByte(entry, '/'); slash >= 0 {
			base = entry[slash+1:]
		}
		if bytes.Equal(base, gitignoreNameBytes) {
			gitignores = append(gitignores, filepath.FromSlash(string(entry)))
			continue
		}
		if detectBaseBytes(base) {
			files = append(files, filepath.FromSlash(string(entry)))
		}
	}
	return files, gitignores, nil
}

func walkFiles(root string, skip func(name string) bool) ([]string, error) {
	sep := string(filepath.Separator)
	rootPrefix := root
	if !strings.HasSuffix(rootPrefix, sep) {
		rootPrefix += sep
	}

	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	dirs := []string{""}
	active := 0
	var walkErr error

	workers := runtime.NumCPU()
	results := make([][]string, workers)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			var subDirs []string
			for {
				mu.Lock()
				for len(dirs) == 0 && active > 0 && walkErr == nil {
					cond.Wait()
				}
				if walkErr != nil || len(dirs) == 0 {
					mu.Unlock()
					return
				}
				rel := dirs[len(dirs)-1]
				dirs = dirs[:len(dirs)-1]
				active++
				mu.Unlock()

				full := root
				if rel != "" {
					full = rootPrefix + rel
				}
				entries, err := readDirUnsorted(full)
				if err != nil && !errors.Is(err, fs.ErrPermission) {
					mu.Lock()
					if walkErr == nil {
						walkErr = err
					}
					active--
					cond.Broadcast()
					mu.Unlock()
					return
				}

				subDirs = subDirs[:0]
				for _, entry := range entries {
					name := entry.Name()
					if skip(name) {
						continue
					}
					if entry.IsDir() {
						if rel == "" {
							subDirs = append(subDirs, name)
						} else {
							subDirs = append(subDirs, rel+sep+name)
						}
					} else if entry.Type().IsRegular() {
						if _, ok := detectName(name); ok {
							if rel == "" {
								results[w] = append(results[w], name)
							} else {
								results[w] = append(results[w], rel+sep+name)
							}
						}
					}
				}

				mu.Lock()
				dirs = append(dirs, subDirs...)
				active--
				if len(subDirs) > 0 || (len(dirs) == 0 && active == 0) {
					cond.Broadcast()
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if walkErr != nil {
		return nil, walkErr
	}
	return slices.Concat(results...), nil
}

func readDirUnsorted(dir string) ([]fs.DirEntry, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	return entries, err
}
