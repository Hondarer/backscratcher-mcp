// Package failure carries a tool failure's cause independently of its display text.
package failure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"regexp/syntax"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	Key          = "backscratcher/error"
	Invalid      = "INVALID_ARGUMENT"
	Disabled     = "TOOL_DISABLED"
	Unsupported  = "UNSUPPORTED_OS"
	Denied       = "POLICY_DENIED"
	Reconnecting = "RECONNECTING"
	Disconnected = "DISCONNECTED"
	Timeout      = "TIMEOUT"
	Changed      = "FILE_CHANGED"
	Missing      = "TARGET_NOT_FOUND"
	Limit        = "OUTPUT_LIMIT"
	Unknown      = "UNKNOWN"
)

type Info struct {
	Code  string `json:"code"`
	Retry string `json:"retry"`
}

type classified struct {
	error
	info Info
}

func (e classified) Unwrap() error { return e.error }
func (i Info) Wrap(err error) error {
	if err == nil {
		return nil
	}
	return classified{err, i}
}
func Reject(code string) Info    { return Info{code, "no"} }
func Uncertain(code string) Info { return Info{code, "unknown"} }

// Temporary marks a refusal before anything was executed that the same request can outlast.
func Temporary(code string) Info { return Info{code, "yes"} }

func Errorf(code, format string, args ...any) error {
	return Reject(code).Wrap(fmt.Errorf(format, args...))
}

func Cause(err error) Info {
	var e classified
	var rpc *jsonrpc.Error
	var timeout net.Error
	var pattern *syntax.Error
	switch {
	case errors.As(err, &e):
		return e.info
	case errors.As(err, &rpc):
		var data map[string]json.RawMessage
		var info Info
		if json.Unmarshal(rpc.Data, &data) == nil && json.Unmarshal(data[Key], &info) == nil {
			return info.Validated()
		}
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &timeout) && timeout.Timeout():
		return Uncertain(Timeout)
	case errors.Is(err, mcp.ErrConnectionClosed), errors.Is(err, net.ErrClosed):
		return Uncertain(Disconnected)
	case errors.Is(err, fs.ErrNotExist):
		return Reject(Missing)
	case errors.As(err, &pattern), errors.Is(err, fs.ErrExist):
		return Reject(Invalid)
	}
	return Uncertain(Unknown)
}

func metadata(meta mcp.Meta) Info {
	switch v := meta[Key].(type) {
	case Info:
		return v
	case map[string]any:
		code, _ := v["code"].(string)
		retry, _ := v["retry"].(string)
		return Info{code, retry}.Validated()
	}
	return Uncertain(Unknown)
}

// Validated accepts only known protocol values from a remote peer.
func (i Info) Validated() Info {
	switch i.Code {
	case Invalid, Disabled, Unsupported, Denied, Reconnecting, Disconnected, Timeout, Changed, Missing, Limit, Unknown:
		if i.Retry == "yes" || i.Retry == "no" || i.Retry == "unknown" {
			return i
		}
	}
	return Uncertain(Unknown)
}

func Result(r *mcp.CallToolResult) Info {
	if r.GetError() != nil {
		return Cause(r.GetError())
	}
	return metadata(r.Meta)
}

// TypedMiddleware is for servers where every tool handler tags its errors.
// The SDK sets an untagged error for schema validation and decoding failures.
func TypedMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return Middleware(func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		res, err := next(ctx, method, req)
		if r, ok := res.(*mcp.CallToolResult); ok && r != nil && r.GetError() != nil {
			var e classified
			if !errors.As(r.GetError(), &e) {
				r.SetError(Reject(Invalid).Wrap(r.GetError()))
			}
		}
		return res, err
	})
}

// Middleware runs before serialization, while SetError's Go error is still available.
// Keep relayed metadata and JSON-RPC data owned by other implementations intact.
func Middleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		res, err := next(ctx, method, req)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return res, err
			}
			return res, wireError(err)
		}
		if r, ok := res.(*mcp.CallToolResult); ok && r != nil && r.IsError {
			if r.Meta == nil {
				r.Meta = mcp.Meta{}
			}
			if _, ok := r.Meta[Key]; !ok {
				r.Meta[Key] = Result(r)
			}
		}
		return res, nil
	}
}

// wireError follows the SDK's rules: the code comes from the wire error in the
// chain, or is Internal error without one, and the message from the outer error. Keep existing data even
// when it cannot accommodate our metadata.
func wireError(err error) *jsonrpc.Error {
	out := &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: err.Error()}
	var rpc *jsonrpc.Error
	if errors.As(err, &rpc) {
		out.Code, out.Data = rpc.Code, rpc.Data
	}
	// Decoding into any would round integers beyond float64 precision.
	data := map[string]json.RawMessage{}
	if len(out.Data) > 0 && (json.Unmarshal(out.Data, &data) != nil || data == nil) {
		return out
	}
	if _, ok := data[Key]; ok {
		return out
	}
	data[Key], _ = json.Marshal(Cause(err)) // Info contains only strings.
	if raw, e := json.Marshal(data); e == nil {
		out.Data = raw
	}
	return out
}
