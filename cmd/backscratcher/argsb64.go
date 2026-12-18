package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/argsb64"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

// argsB64 is the startup option that carries options as a Base64 JSON array of strings, so that
// their values reach the target unchanged whatever shells lie on the way.
const argsB64 = argsb64.Option

// isArgsB64 reports whether arg names --args-b64; see argsb64.IsOption.
func isArgsB64(arg string) (value string, inline, ok bool) { return argsb64.IsOption(arg) }

// expandArgsB64 replaces every --args-b64 STRING (or --args-b64=STRING) in args with the options
// STRING holds, in its place. The result is parsed as an ordinary command line.
func expandArgsB64(args []string) ([]string, error) {
	var out []string
	for i := 0; i < len(args); i++ {
		value, inline, ok := isArgsB64(args[i])
		if !ok {
			out = append(out, args[i])
			continue
		}
		if !inline {
			if i+1 >= len(args) {
				return nil, errors.New("--args-b64 needs a value")
			}
			i++
			value = args[i]
		}
		opts, err := decodeArgs(value)
		if err != nil {
			return nil, fmt.Errorf("--args-b64: %w", err)
		}
		out = append(out, opts...)
	}
	return out, nil
}

// encodeArgs returns the --args-b64 value of args (the same code profiles and register use).
func encodeArgs(args []string) string { return argsb64.Encode(args) }

// decodeArgs reads s as Base64 (standard or URL-safe characters, with or without padding) of a
// JSON array of strings, none of which is --args-b64.
func decodeArgs(s string) ([]string, error) {
	s = strings.NewReplacer("-", "+", "_", "/").Replace(s)
	enc := base64.RawStdEncoding
	if strings.HasSuffix(s, "=") {
		enc = base64.StdEncoding
	}
	data, err := enc.Strict().DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("not Base64: %v", err)
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || raw == nil {
		return nil, errors.New("not a JSON array of strings")
	}
	opts := make([]string, len(raw))
	for i, r := range raw {
		if err := json.Unmarshal(r, &opts[i]); err != nil || !bytes.HasPrefix(r, []byte(`"`)) {
			return nil, fmt.Errorf("not a JSON array of strings: element %d is not a string", i+1)
		}
		if _, _, nested := isArgsB64(opts[i]); nested {
			return nil, fmt.Errorf("element %d is --args-b64, which cannot be nested", i+1)
		}
	}
	return opts, nil
}

func jsonStrings(v any) []byte { return argsb64.JSON(v) }

const argsUsage = `usage: backscratcher args encode -- OPTION...
       backscratcher args decode STRING

Encode target startup options as an --args-b64 value, or decode one. Base64 is not
encryption; do not include secrets. Nested --args-b64 options are rejected when decoded.
`

func argsGroup() *cmdline.Group {
	return &cmdline.Group{
		Prog:  "backscratcher args",
		Usage: argsUsage,
		Commands: []cmdline.Command{
			{Name: "encode", Summary: "print the --args-b64 value of the options after --", Run: argsEncode},
			{Name: "decode", Summary: "print the options of an --args-b64 value, one JSON string per line", Run: argsDecode},
		},
	}
}

func argsMain(args []string, cio cmdline.IO) int { return argsGroup().Run(args, cio) }

const argsEncodeUsage = `usage: backscratcher args encode -- OPTION...

Print the options after -- as a JSON array of strings in URL-safe Base64 without padding, for
use as --args-b64. The options reach backscratcher unchanged through any shell. Base64 is not
encryption; do not include secrets. Nested --args-b64 options are rejected when decoded.
`

func argsEncode(args []string, cio cmdline.IO) int {
	const prog = "backscratcher args encode"
	if len(args) > 0 && cmdline.IsHelp(args[0]) {
		fmt.Fprint(cio.Stdout, argsEncodeUsage)
		return cmdline.ExitOK
	}
	if len(args) == 0 || args[0] != "--" {
		return cmdline.Usage(cio.Stderr, prog, argsEncodeUsage, "-- is required before the options")
	}
	if len(args) == 1 {
		return cmdline.Usage(cio.Stderr, prog, argsEncodeUsage, "OPTION is required after --")
	}
	fmt.Fprintln(cio.Stdout, encodeArgs(args[1:]))
	return cmdline.ExitOK
}

const argsDecodeUsage = `usage: backscratcher args decode STRING

Print the options of an --args-b64 value, each as a JSON string ("...") on its own line.
STRING may use the standard or the URL-safe Base64 characters, with or without padding.
`

func argsDecode(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher args decode", argsDecodeUsage)
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	switch {
	case len(rest) == 0:
		return fs.Fail(cio, "STRING is required")
	case len(rest) > 1:
		return fs.Fail(cio, "unexpected argument %q", rest[1])
	}
	opts, err := decodeArgs(rest[0])
	if err != nil {
		return fs.Fail(cio, "%v", err)
	}
	var b strings.Builder
	for _, o := range opts {
		b.Write(jsonStrings(o))
		b.WriteByte('\n')
	}
	_, _ = io.WriteString(cio.Stdout, b.String())
	return cmdline.ExitOK
}
