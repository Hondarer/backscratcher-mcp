package tools

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// cronEnvRe matches an environment line of a crontab (NAME=value).
var cronEnvRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\s*=`)

// cronFile is a crontab file to read.
type cronFile struct {
	path    string
	hasUser bool   // the sixth field is the user (system crontabs)
	user    string // the owner of a user crontab
}

// readCron reads the cron files below root ("/" on the host) and returns the jobs and the warnings
// about files and directories that cannot be read. Each file is checked against the read policy.
func (d *Deps) readCron(root string) (jobs []SchedJob, warnings []string) {
	at := func(p string) string { return filepath.Join(root, filepath.FromSlash(p)) }
	rel := func(p string) string {
		if r, err := filepath.Rel(root, p); err == nil {
			return "/" + filepath.ToSlash(r)
		}
		return p
	}
	warn := func(p string, err error) {
		if !errors.Is(err, fs.ErrNotExist) {
			warnings = append(warnings, fmt.Sprintf("%s: %v", rel(p), err))
		}
	}
	// readDir returns the regular files of a directory, by name.
	readDir := func(dir string) []string {
		ents, err := os.ReadDir(dir)
		if err != nil {
			warn(dir, err)
			return nil
		}
		var files []string
		for _, e := range ents {
			p := filepath.Join(dir, e.Name())
			if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
				files = append(files, p)
			}
		}
		return files
	}

	files := []cronFile{{path: at("/etc/crontab"), hasUser: true}}
	for _, p := range readDir(at("/etc/cron.d")) {
		files = append(files, cronFile{path: p, hasUser: true})
	}
	seen := map[string]bool{}
	for _, dir := range []string{"/var/spool/cron/crontabs", "/var/spool/cron"} {
		for _, p := range readDir(at(dir)) {
			if !seen[p] {
				seen[p] = true
				files = append(files, cronFile{path: p, user: filepath.Base(p)})
			}
		}
	}
	for _, cf := range files {
		if err := d.Policy.CheckRead(cf.path); err != nil {
			warn(cf.path, err)
			continue
		}
		got, err := parseCronFile(cf)
		if err != nil {
			warn(cf.path, err)
			continue
		}
		for i := range got {
			got[i].File = rel(cf.path)
		}
		jobs = append(jobs, got...)
	}

	for _, period := range []string{"hourly", "daily", "weekly", "monthly"} {
		for _, p := range readDir(at("/etc/cron." + period)) {
			if fi, err := os.Stat(p); err != nil || fi.Mode().Perm()&0o111 == 0 {
				continue // run-parts runs executable files only
			}
			if err := d.Policy.CheckRead(p); err != nil {
				warn(p, err)
				continue
			}
			jobs = append(jobs, SchedJob{Source: "cron", Name: filepath.Base(p), Schedule: "@" + period, Command: rel(p), User: "root", File: rel(p)})
		}
	}
	slices.SortStableFunc(jobs, func(a, b SchedJob) int { return strings.Compare(a.File, b.File) })
	return jobs, warnings
}

// parseCronFile reads the jobs of one crontab file.
func parseCronFile(cf cronFile) ([]SchedJob, error) {
	f, err := os.Open(cf.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var jobs []SchedJob
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if j, ok := parseCronLine(sc.Text(), cf.hasUser); ok {
			if !cf.hasUser {
				j.User = cf.user
			}
			j.Name = filepath.Base(cf.path)
			jobs = append(jobs, j)
		}
	}
	return jobs, sc.Err()
}

// parseCronLine reads one line: five time fields or @name, the user when hasUser, then the command.
// Blank lines, comments, environment lines and lines that are too short give ok=false.
func parseCronLine(line string, hasUser bool) (SchedJob, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") || cronEnvRe.MatchString(line) {
		return SchedJob{}, false
	}
	fields := strings.Fields(line)
	n := 5
	if strings.HasPrefix(fields[0], "@") {
		n = 1
	}
	need := n + 1
	if hasUser {
		need++
	}
	if len(fields) < need {
		return SchedJob{}, false
	}
	j := SchedJob{Source: "cron", Schedule: strings.Join(fields[:n], " ")}
	rest := fields[n:]
	if hasUser {
		j.User, rest = rest[0], rest[1:]
	}
	// Keep the command as written, with its inner spacing: drop the leading fields from the line.
	cmd := line
	for range n + len(fields[n:]) - len(rest) {
		cmd = strings.TrimLeft(cmd, " \t")
		cmd = strings.TrimLeft(cmd[len(strings.Fields(cmd)[0]):], " \t")
	}
	j.Command = cmd
	return j, true
}
