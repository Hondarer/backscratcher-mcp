// Package profile reads connection profiles: one JSON file per profile that names the command that
// reaches the target, the options of the local bridge and the options of the target's backscratcher.
// bridge --profile and session start --profile expand a profile into the arguments of the command
// line. The profile holds no secret values (passwords are stored by 'backscratcher ssh-pass').
package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/argsb64"
	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

// DirEnv overrides the directory that holds the profiles.
const DirEnv = "BACKSCRATCHER_PROFILE_DIR"

// Profile is the content of a profile file.
type Profile struct {
	// Command starts backscratcher on the target, up to and including --mcp. It is required.
	Command []string `json:"command"`
	// Bridge holds options of the local bridge (any option of bridge, in the form of the command line).
	Bridge []string `json:"bridge,omitempty"`
	// Target holds options of the target's backscratcher, appended to Command as --args-b64.
	Target      []string `json:"target,omitempty"`
	Description string   `json:"description,omitempty"`
}

// Dir returns the directory that holds one NAME.json file per profile.
func Dir() (string, error) {
	if d := os.Getenv(DirEnv); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "backscratcher", "profiles"), nil
}

// CheckName checks a profile name: letters, digits and . _ - only, starting with a letter or digit.
func CheckName(name string) error {
	if name == "" {
		return errors.New("the profile name is empty")
	}
	for i, c := range []byte(name) {
		alnum := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		if !alnum && (i == 0 || c != '.' && c != '_' && c != '-') {
			return fmt.Errorf("invalid profile name %q: use letters, digits, '.', '_' and '-', starting with a letter or digit", name)
		}
	}
	return nil
}

// Path returns the file of the profile name.
func Path(name string) (string, error) {
	if err := CheckName(name); err != nil {
		return "", err
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name+".json"), nil
}

// Load reads the profile name. The file must be a file of the current user (or root) that the group
// and others cannot write to; an unknown key or a bad value is an error.
func Load(name string) (*Profile, error) {
	path, err := Path(name)
	if err != nil {
		return nil, err
	}
	_, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("profile %q not found (%s); list them with: backscratcher profile list", name, path)
	}
	f, err := ownerdir.OpenTrusted(path)
	if err != nil {
		return nil, fmt.Errorf("profile %q: %w", name, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("profile %q: %w", name, err)
	}
	p, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("profile %q (%s): %w", name, path, err)
	}
	return p, nil
}

// Parse decodes the JSON of a profile and checks it.
func Parse(data []byte) (*Profile, error) {
	// Keys are matched exactly (the JSON decoder alone ignores case).
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		return nil, fmt.Errorf("not a JSON object: %w", err)
	}
	for k := range keys {
		switch k {
		case "command", "bridge", "target", "description":
		default:
			return nil, fmt.Errorf("unknown key %q (use command, bridge, target and description)", k)
		}
	}
	var p Profile
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	if len(p.Command) == 0 || p.Command[0] == "" {
		return nil, errors.New("command is required (the command that starts backscratcher on the target, up to --mcp)")
	}
	if slices.Contains(p.Bridge, "--") {
		return nil, errors.New("bridge must hold options only: \"--\" is not allowed (the command is in command)")
	}
	for _, a := range p.Bridge {
		if name := strings.TrimLeft(a, "-"); a != name && (name == "profile" || strings.HasPrefix(name, "profile=")) {
			return nil, errors.New("bridge cannot hold --profile")
		}
	}
	for i, a := range p.Target {
		if _, _, nested := argsb64.IsOption(a); nested {
			return nil, fmt.Errorf("target element %d is --args-b64, which cannot be nested", i+1)
		}
	}
	return &p, nil
}

// TargetCommand returns Command followed by the Target options as --args-b64 (the encoding of
// 'backscratcher args encode'); without Target options it returns Command as it is.
func (p *Profile) TargetCommand() []string {
	cmd := slices.Clone(p.Command)
	if len(p.Target) > 0 {
		cmd = append(cmd, "--"+argsb64.Option, argsb64.Encode(p.Target))
	}
	return cmd
}

// Args returns the arguments of bridge or session start that the profile stands for: the bridge
// options, then -- and the command with the target options.
func (p *Profile) Args() []string {
	return append(append(slices.Clone(p.Bridge), "--"), p.TargetCommand()...)
}

// Expand replaces --profile NAME (or --profile=NAME) in the options of a bridge or session start
// command line. The options of the profile come first and those of the command line after them,
// so a single-valued option of the command line wins and repeatable options use both. A COMMAND
// after -- replaces the command of the profile, and then the target options of the profile are not
// used. Without --profile, args is returned as it is.
func Expand(args []string) ([]string, error) {
	head, tail, hasCommand := args, []string(nil), false
	if i := slices.Index(args, "--"); i >= 0 {
		head, tail, hasCommand = args[:i], args[i+1:], true
	}
	var name string
	var found bool
	rest := make([]string, 0, len(head))
	for i := 0; i < len(head); i++ {
		opt := strings.TrimPrefix(strings.TrimPrefix(head[i], "-"), "-")
		var value string
		switch {
		case !strings.HasPrefix(head[i], "-"):
			rest = append(rest, head[i])
			continue
		case opt == "profile":
			if i+1 >= len(head) {
				return nil, errors.New("--profile needs a profile name")
			}
			i++
			value = head[i]
		case strings.HasPrefix(opt, "profile="):
			value = strings.TrimPrefix(opt, "profile=")
		default:
			rest = append(rest, head[i])
			continue
		}
		if found {
			return nil, errors.New("--profile is given more than once")
		}
		name, found = value, true
	}
	if !found {
		return args, nil
	}
	p, err := Load(name)
	if err != nil {
		return nil, err
	}
	out := append(slices.Clone(p.Bridge), rest...)
	out = append(out, "--")
	if hasCommand {
		return append(out, tail...), nil
	}
	return append(out, p.TargetCommand()...), nil
}

// Entry is one profile of List.
type Entry struct {
	Name        string
	Description string
	Err         error // the profile cannot be used
}

// List returns the profiles of the profile directory, sorted by name. A missing directory has none.
func List() ([]Entry, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	des, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, de := range des {
		name, ok := strings.CutSuffix(de.Name(), ".json")
		if !ok || de.IsDir() || CheckName(name) != nil {
			continue
		}
		e := Entry{Name: name}
		if p, err := Load(name); err != nil {
			e.Err = err
		} else {
			e.Description = p.Description
		}
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b Entry) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}
