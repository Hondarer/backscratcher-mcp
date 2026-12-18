package main

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/argsb64"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/profile"
)

const profileUsage = `usage: backscratcher profile COMMAND

A profile is a JSON file NAME.json in the profile directory specifying the command that
reaches the target, the local bridge options, and the target options:

  { "command": ["ssh", "-T", "target", "/path/to/backscratcher", "--mcp"],
    "bridge": ["--transfer-allow-path", "/work"], "target": ["--allow-write"], "description": "..." }

Use it with bridge --profile NAME, session start --profile NAME, and register --profile NAME.
Do not put passwords or other secrets in a profile. The profile directory is
BACKSCRATCHER_PROFILE_DIR, or backscratcher/profiles in the user's configuration directory.
`

func profileGroup() *cmdline.Group {
	return &cmdline.Group{
		Prog:  "backscratcher profile",
		Usage: profileUsage,
		Commands: []cmdline.Command{
			{Name: "list", Summary: "list profile names and descriptions", Run: profileList},
			{Name: "show", Summary: "print a profile and its expanded command line", Run: profileShow},
			{Name: "dir", Summary: "print the profile directory", Run: profileDir},
		},
	}
}

func profileMain(args []string, cio cmdline.IO) int { return profileGroup().Run(args, cio) }

const profileListUsage = `usage: backscratcher profile list

Print the name and the description of each profile in the profile directory, separated by a
tab. A profile that cannot be used shows the reason in place of the description.
`

func profileList(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher profile list", profileListUsage)
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) > 0 {
		return fs.Fail(cio, "unexpected argument %q", rest[0])
	}
	entries, err := profile.List()
	if err != nil {
		fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
		return cmdline.ExitFailure
	}
	for _, e := range entries {
		text := e.Description
		if e.Err != nil {
			text = "(unusable: " + e.Err.Error() + ")"
		}
		fmt.Fprintf(cio.Stdout, "%s\t%s\n", e.Name, oneLine(text))
	}
	return cmdline.ExitOK
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

const profileShowUsage = `usage: backscratcher profile show NAME

Print the profile file path, its fields, and the command line that bridge --profile NAME runs.
When "target" is non-empty, its options are encoded as --args-b64 (put the target command up
to --mcp in "command").
`

func profileShow(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher profile show", profileShowUsage)
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	switch {
	case len(rest) == 0:
		return fs.Fail(cio, "NAME is required")
	case len(rest) > 1:
		return fs.Fail(cio, "unexpected argument %q", rest[1])
	}
	p, err := profile.Load(rest[0])
	if err != nil {
		fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
		return cmdline.ExitFailure
	}
	path, _ := profile.Path(rest[0])
	sh := shellPOSIX
	if runtime.GOOS == "windows" {
		sh = shellPowerShell
	}
	fmt.Fprintf(cio.Stdout, "file: %s\n", path)
	if p.Description != "" {
		fmt.Fprintf(cio.Stdout, "description: %s\n", oneLine(p.Description))
	}
	fmt.Fprintf(cio.Stdout, "command: %s\n", jsonArray(p.Command))
	fmt.Fprintf(cio.Stdout, "bridge: %s\n", jsonArray(p.Bridge))
	fmt.Fprintf(cio.Stdout, "target: %s\n", jsonArray(p.Target))
	if len(p.Target) > 0 {
		fmt.Fprintf(cio.Stdout, "--%s: %s\n", argsb64.Option, argsb64.Encode(p.Target))
	}
	fmt.Fprintf(cio.Stdout, "command line: %s\n", sh.line(append([]string{"backscratcher", "bridge"}, p.Args()...)))
	return cmdline.ExitOK
}

const profileDirUsage = `usage: backscratcher profile dir

Print the profile directory.
`

func profileDir(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher profile dir", profileDirUsage)
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) > 0 {
		return fs.Fail(cio, "unexpected argument %q", rest[0])
	}
	dir, err := profile.Dir()
	if err != nil {
		fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
		return cmdline.ExitFailure
	}
	fmt.Fprintln(cio.Stdout, dir)
	return cmdline.ExitOK
}
