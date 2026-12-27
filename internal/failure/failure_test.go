package failure

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestCause(t *testing.T) {
	for _, c := range []struct {
		err  error
		want Info
	}{
		{context.DeadlineExceeded, Uncertain(Timeout)},
		{mcp.ErrConnectionClosed, Uncertain(Disconnected)},
		{errors.New("policy: denied"), Uncertain(Unknown)},
		{Errorf(Unsupported, "platform"), Reject(Unsupported)},
		{Temporary(Unknown).Wrap(errors.New("busy")), Info{Unknown, "yes"}},
		{&fs.PathError{Op: "open", Path: "f", Err: fs.ErrExist}, Reject(Invalid)},
	} {
		if got := Cause(fmt.Errorf("wrapped: %w", c.err)); got != c.want {
			t.Error(got)
		}
	}
}

func TestRPCData(t *testing.T) {
	original := &jsonrpc.Error{Code: 123, Message: "message", Data: []byte(`{"other":{"id":9007199254740993}}`)}
	f := Middleware(func(context.Context, string, mcp.Request) (mcp.Result, error) {
		return nil, Reject(Denied).Wrap(fmt.Errorf("outer: %w", original))
	})
	_, err := f(t.Context(), "tools/call", nil)
	rpc := err.(*jsonrpc.Error)
	if rpc.Code != 123 || rpc.Message != "outer: message" || Cause(err) != Reject(Denied) || string(rpc.Data) != `{"backscratcher/error":{"code":"POLICY_DENIED","retry":"no"},"other":{"id":9007199254740993}}` {
		t.Error(rpc, string(rpc.Data))
	}
}

func TestRPCDataPreserved(t *testing.T) {
	for _, data := range []string{`null`, `[9007199254740993]`, `"detail"`, `{"backscratcher/error":{"code":"TIMEOUT","retry":"unknown"}}`} {
		original := &jsonrpc.Error{Code: 123, Message: "inner", Data: []byte(data)}
		got := wireError(fmt.Errorf("outer: %w", original))
		if got.Code != 123 || got.Message != "outer: inner" || string(got.Data) != data || original.Message != "inner" {
			t.Errorf("got %+v, data %s", got, got.Data)
		}
	}
}

// An error without a JSON-RPC code keeps the code that the SDK gives it, not 0.
func TestRPCDefaultCode(t *testing.T) {
	for _, err := range []error{errors.New("plain"), Errorf(Invalid, "bad path"), Temporary(Reconnecting).Wrap(errors.New("wait"))} {
		if got := wireError(err); got.Code != jsonrpc.CodeInternalError || got.Message != err.Error() || Cause(got) != Cause(err) {
			t.Errorf("%v: got %+v, data %s", err, got, got.Data)
		}
	}
}
