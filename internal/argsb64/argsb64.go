// Package argsb64 encodes startup options of the target as the value of --args-b64: a JSON array of
// strings in URL-safe Base64 without padding. 'backscratcher args encode', profiles and 'register'
// all use it, so that the values reach the target unchanged whatever shells lie on the way.
package argsb64

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
)

// Option is the name of the startup option that carries the encoded value.
const Option = "args-b64"

// IsOption reports whether arg names --args-b64 (or -args-b64) and returns its value when it is
// given in the same argument (--args-b64=STRING).
func IsOption(arg string) (value string, inline, ok bool) {
	name, found := strings.CutPrefix(arg, "-")
	if !found {
		return "", false, false
	}
	name = strings.TrimPrefix(name, "-")
	if name == Option {
		return "", false, true
	}
	if v, found := strings.CutPrefix(name, Option+"="); found {
		return v, true, true
	}
	return "", false, false
}

// Encode returns the URL-safe Base64 without padding of the JSON array of args.
func Encode(args []string) string {
	return base64.RawURLEncoding.EncodeToString(JSON(args))
}

// JSON returns v as compact JSON, keeping <, > and & as they are.
func JSON(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v) // strings always encode
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}
