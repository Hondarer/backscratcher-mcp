//go:build windows

package proc

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// lookupPath mirrors os/exec.LookPath while reading PATH and PATHEXT from the child environment.
// Session setup can change PATH, so argv must resolve against the environment passed to the child.
func lookupPath(file string, env []string) (string, error) {
	if file == "" || file == "." || file == ".." {
		return "", &exec.Error{Name: file, Err: exec.ErrNotFound}
	}
	exts := pathExts(env)
	if strings.ContainsAny(file, `:\/`) {
		found, err := findWindowsExecutable(file, exts)
		if err != nil {
			return "", &exec.Error{Name: file, Err: err}
		}
		return found, nil
	}

	var dotPath string
	var dotErr error
	if !envHas(env, "NoDefaultCurrentDirectoryInExePath") {
		if found, err := findWindowsExecutable(filepath.Join(".", file), exts); err == nil {
			dotPath, dotErr = found, &exec.Error{Name: file, Err: exec.ErrDot}
		}
	}
	for _, dir := range filepath.SplitList(envValue(env, "PATH", true)) {
		if dir == "" {
			continue
		}
		found, err := findWindowsExecutable(filepath.Join(dir, file), exts)
		if err != nil {
			continue
		}
		if !filepath.IsAbs(found) {
			if dotErr == nil {
				dotPath, dotErr = found, &exec.Error{Name: file, Err: exec.ErrDot}
			}
			continue
		}
		if dotErr != nil {
			dotInfo, dotStatErr := os.Lstat(dotPath)
			foundInfo, foundStatErr := os.Lstat(found)
			if dotStatErr != nil || foundStatErr != nil || !os.SameFile(dotInfo, foundInfo) {
				return dotPath, dotErr
			}
		}
		return found, nil
	}
	if dotErr != nil {
		return dotPath, dotErr
	}
	return "", &exec.Error{Name: file, Err: exec.ErrNotFound}
}

// pathExts mirrors os/exec's PATHEXT handling using the child's environment because session setup
// may change which executable extensions are available for argv resolution.
func pathExts(env []string) []string {
	value := envValue(env, "PATHEXT", true)
	if value == "" {
		return []string{".com", ".exe", ".bat", ".cmd"}
	}
	var exts []string
	for _, ext := range strings.Split(strings.ToLower(value), ";") {
		if ext == "" {
			continue
		}
		if ext[0] != '.' {
			ext = "." + ext
		}
		exts = append(exts, ext)
	}
	return exts
}

// findWindowsExecutable mirrors the Windows file and extension checks used by os/exec.LookPath.
// It receives extensions from the child environment because session setup may change PATHEXT.
func findWindowsExecutable(file string, exts []string) (string, error) {
	check := func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && !info.IsDir()
	}
	if len(exts) == 0 {
		if check(file) {
			return file, nil
		}
		return "", fs.ErrNotExist
	}
	hasExt := filepath.Ext(file) != ""
	if hasExt && check(file) {
		return file, nil
	}
	for _, ext := range exts {
		if candidate := file + ext; check(candidate) {
			return candidate, nil
		}
	}
	if hasExt {
		return "", fs.ErrNotExist
	}
	return "", exec.ErrNotFound
}

// envHas checks for a child environment name without consulting the host process environment.
// Windows lookup options must follow the same filtered environment as PATH after session setup.
func envHas(env []string, name string) bool {
	for _, kv := range env {
		key, _, ok := strings.Cut(kv, "=")
		if ok && strings.EqualFold(key, name) {
			return true
		}
	}
	return false
}
