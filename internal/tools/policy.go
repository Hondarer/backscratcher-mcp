package tools

import (
	"cmp"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// pathArgs is implemented by input types that report read and write paths for policy checks.
type pathArgs interface {
	PathArgs() (read, write []string)
}

// entryPathArgs is implemented by input types that change a directory entry itself (remove, rename,
// replace by rename, create a link). Those paths are checked with CheckWriteEntry, not CheckWrite.
type entryPathArgs interface {
	EntryPathArgs() (entry []string)
}

// commandArgs is implemented by input types that report invoked programs and command text for policy checks.
type commandArgs interface {
	CommandArgs(defaultShell string) (programs []string, text string)
}

// checkPolicy validates that the tool input satisfies configured path and command policies.
func (d *Deps) checkPolicy(in any) error {
	if pa, ok := in.(pathArgs); ok {
		read, write := pa.PathArgs()
		for _, p := range read {
			if err := d.Policy.CheckRead(p); err != nil {
				return err
			}
		}
		for _, p := range write {
			if err := d.Policy.CheckWrite(p); err != nil {
				return err
			}
		}
	}
	if ea, ok := in.(entryPathArgs); ok {
		for _, p := range ea.EntryPathArgs() {
			if err := d.Policy.CheckWriteEntry(p); err != nil {
				return err
			}
		}
	}
	if ca, ok := in.(commandArgs); ok {
		programs, text := ca.CommandArgs(d.DefaultShell)
		if err := d.Policy.CheckCommand(programs, text); err != nil {
			return err
		}
	}
	return nil
}

// confirmID identifies the elicitation confirmation request.
const confirmID = "confirm"

// confirm requests user confirmation via MCP elicitation (SEP-2322).
//
// On the initial call it returns a non-nil CallToolResult carrying the elicitation prompt and an HMAC state
// bound to the tool name and arguments. On retry with a matching state and accepted response, it returns nil, nil.
// If the client does not support elicitation, it returns an error.
func (d *Deps) confirm(req *mcp.CallToolRequest, name string, in any) (ask *mcp.CallToolResult, err error) {
	if p := req.Session.InitializeParams(); p == nil || p.Capabilities == nil || p.Capabilities.Elicitation == nil {
		return nil, fmt.Errorf("policy: %s requires confirmation by the user, but the client cannot ask the user (no elicitation support)", name)
	}
	// Verify that the confirmation response matches the HMAC state for these exact arguments.
	state := d.confirmState(name, req.Params.Arguments)
	if resp, ok := req.Params.InputResponses[confirmID]; ok && hmac.Equal([]byte(req.Params.RequestState), []byte(state)) {
		r, ok := resp.(*mcp.ElicitResult)
		switch {
		case !ok:
			return nil, fmt.Errorf("policy: unexpected confirmation response %T", resp)
		case r.Action != "accept":
			return nil, fmt.Errorf("policy: the user did not allow %s (%s)", name, r.Action)
		}
		if v, ok := r.Content["approve"].(bool); ok && !v {
			return nil, fmt.Errorf("policy: the user did not allow %s", name)
		}
		return nil, nil
	}

	args := in
	if r, ok := in.(audit.Redactor); ok {
		args = r.AuditArgs()
	}
	b, _ := json.Marshal(args)
	s := clipMiddle(d.mask(string(b)), confirmArgsLimit)
	host, _ := os.Hostname()
	return &mcp.CallToolResult{
		InputRequests: mcp.InputRequestMap{confirmID: &mcp.ElicitParams{
			Message: fmt.Sprintf("backscratcher on %s: allow %s with %s?", host, name, s),
			RequestedSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"approve": map[string]any{"type": "boolean", "title": "Allow this operation", "default": true},
				},
				"required": []string{"approve"},
			},
		}},
		RequestState: state,
	}, nil
}

// confirmArgsLimit is the length in bytes of the arguments shown in a confirmation message.
const confirmArgsLimit = 1000

// clipMiddle shortens s to about limit bytes by omitting its middle, so that both the start and the end
// of the arguments (where a destructive option often is) stay visible, and says how much was omitted.
// It never cuts a character.
func clipMiddle(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	head, tail := limit*6/10, limit*3/10
	h := s[:head]
	h = h[:len(h)-textenc.IncompleteTail([]byte(h))]
	t := s[len(s)-tail:]
	for len(t) > 0 && !utf8.RuneStart(t[0]) {
		t = t[1:]
	}
	return fmt.Sprintf("%s ... [%d bytes omitted] ... %s", h, len(s)-len(h)-len(t), t)
}

// confirmState signs the tool name and arguments. The key is created each time the server starts.
func (d *Deps) confirmState(name string, args []byte) string {
	d.keyOnce.Do(func() {
		d.confirmKey = make([]byte, 32)
		rand.Read(d.confirmKey)
	})
	m := hmac.New(sha256.New, d.confirmKey)
	m.Write([]byte(name))
	m.Write([]byte{0})
	m.Write(args)
	return hex.EncodeToString(m.Sum(nil))
}

// mask hides the client proxy credential in s.
func (d *Deps) mask(s string) string {
	if d.Proxy != nil {
		return d.Proxy.Mask(s)
	}
	return s
}

// redact applies policy redaction and the proxy credential mask to s.
func (d *Deps) redact(s string) string { return d.mask(d.Policy.RedactString(s)) }

// redactOutput applies redaction to every string in the output.
func redactOutput[T any](d *Deps, res *mcp.CallToolResult, out T) (*mcp.CallToolResult, T) {
	if res != nil {
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				tc.Text = d.redact(tc.Text)
			}
		}
	}
	v := reflect.New(reflect.TypeOf(&out).Elem()).Elem()
	v.Set(reflect.ValueOf(&out).Elem())
	redactValue(d, v)
	if v.Kind() == reflect.Interface && v.IsNil() {
		// A nil interface value (T is an interface type such as any) has no dynamic type to assert.
		return res, out
	}
	return res, v.Interface().(T)
}

func redactValue(d *Deps, v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		if v.CanSet() {
			v.SetString(d.redact(v.String()))
		}
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			e := v.Elem()
			if v.Kind() == reflect.Interface {
				// The value inside an interface cannot be modified in place, so modify a copy and put it back.
				c := reflect.New(e.Type()).Elem()
				c.Set(e)
				redactValue(d, c)
				if v.CanSet() {
					v.Set(c)
				}
				return
			}
			redactValue(d, e)
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				redactValue(d, v.Field(i))
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			redactValue(d, v.Index(i))
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			e := v.MapIndex(k)
			c := reflect.New(e.Type()).Elem()
			c.Set(e)
			redactValue(d, c)
			v.SetMapIndex(k, c)
		}
	}
}

// The paths each tool input reads and writes.

func (in FsListInput) PathArgs() (read, write []string) {
	return []string{cmp.Or(in.Path, ".")}, nil
}
func (in FsStatInput) PathArgs() (read, write []string)  { return []string{in.Path}, nil }
func (in FsReadInput) PathArgs() (read, write []string)  { return []string{in.Path}, nil }
func (in FsEditInput) PathArgs() (read, write []string)  { return nil, []string{in.Path} }
func (in FsWriteInput) PathArgs() (read, write []string) { return nil, []string{in.Path} }
func (in FsMkdirInput) PathArgs() (read, write []string) { return nil, []string{in.Path} }
func (in FsMoveInput) EntryPathArgs() []string           { return []string{in.Source, in.Destination} }
func (in FsCopyInput) PathArgs() (read, write []string)  { return []string{in.Source}, nil }
func (in FsCopyInput) EntryPathArgs() []string           { return []string{in.Destination} }
func (in FsSymlinkInput) EntryPathArgs() []string        { return []string{in.Path} }
func (in FsRemoveInput) EntryPathArgs() []string         { return []string{in.Path} }
func (in FsChmodInput) PathArgs() (read, write []string) { return nil, []string{in.Path} }
func (in SearchGrepInput) PathArgs() (read, write []string) {
	return []string{cmp.Or(in.Path, ".")}, nil
}
func (in SearchFindInput) PathArgs() (read, write []string) {
	return []string{cmp.Or(in.Path, ".")}, nil
}
func (in FsManifestInput) PathArgs() (read, write []string) {
	return []string{cmp.Or(in.Path, ".")}, nil
}
