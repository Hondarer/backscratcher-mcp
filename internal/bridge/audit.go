package bridge

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// maxTargetSummary bounds the target field of a local audit record.
const maxTargetSummary = 200

// OpenAudit opens the local audit log of a bridge or session (--log-file, --log-max-bytes, --no-log)
// and returns it for Options.Audit. session is the session name ("" for bridge). The default
// destination is audit.DefaultLocalFile; a default destination that cannot be opened is reported
// on warn and the log is left off, whereas a destination given with --log-file fails. Secrets are
// masked as in the target's log, with the built-in redactions always on.
func OpenAudit(opt Options, session string, warn func(string)) (*audit.Logger, error) {
	if opt.NoLog {
		return nil, nil
	}
	path, explicit := opt.LogFile, opt.LogFile != ""
	if !explicit {
		path = audit.DefaultLocalFile()
	}
	if path == "" {
		return nil, nil
	}
	al, err := audit.OpenLocal(path, opt.LogMaxBytes, "session", session, "target", TargetSummary(opt.Command))
	if err != nil {
		if explicit {
			return nil, fmt.Errorf("open audit log: %w", err)
		}
		warn(fmt.Sprintf("warning: local audit log %s is off: %v", path, err))
		return nil, nil
	}
	if pol, err := policy.New(policy.Options{Redact: true}, nil); err == nil {
		al.SetMask(pol.RedactString)
	}
	return al, nil
}

// sshValueOptions are the ssh options whose next word is their value, not a host or a path.
const sshValueOptions = "BbcDEeFIiJLlmOopQRSWw"

// TargetSummary describes the route to the target for the local audit log: the words of COMMAND
// that are not options (the host names of the hops and the path of backscratcher on the target),
// without the values of ssh options, whose values may hold credentials. It is bounded in length.
func TargetSummary(command []string) string {
	var words []string
	skip := false
	for i, w := range command {
		switch {
		case skip:
			skip = false
		case i == 0:
			words = append(words, filepath.Base(w))
		case strings.HasPrefix(w, "-"):
			skip = len(w) == 2 && strings.Contains(sshValueOptions, w[1:])
		default:
			words = append(words, w)
		}
	}
	s := strings.Join(words, " ")
	if len(s) > maxTargetSummary {
		s = strings.ToValidUTF8(s[:maxTargetSummary], "") + "..."
	}
	return s
}

// record writes one operation of the local audit log. Writing never fails the operation.
func (r *Relay) record(op string, args any, start time.Time, err error, result map[string]any) {
	r.audit.Record(audit.Call{Name: op, Args: args, Duration: time.Since(start), Err: err, Result: result})
}

// auditedConfirm records the answer to each confirmation request that the relay asks locally (the
// terminal prompt of a foreground session, or session approve).
func (r *Relay) auditedConfirm(confirm func(context.Context, *mcp.ElicitParams) (*mcp.ElicitResult, error)) func(context.Context, *mcp.ElicitParams) (*mcp.ElicitResult, error) {
	return func(ctx context.Context, params *mcp.ElicitParams) (*mcp.ElicitResult, error) {
		start := time.Now()
		res, err := confirm(ctx, params)
		var result map[string]any
		if res != nil {
			result = map[string]any{"action": res.Action}
		}
		r.record("confirm", map[string]any{"message": params.Message}, start, err, result)
		return res, err
	}
}

// recordStart records the new connection, the forwards that the options define and remote-dns.
func (r *Relay) recordStart(init *mcp.InitializeResult, opt Options, proxy bool) {
	r.mu.Lock()
	r.connAt = time.Now()
	r.mu.Unlock()
	r.record("connect", map[string]any{
		"reconnect": opt.Reconnect, "remote_dns": opt.RemoteDNS, "proxy": proxy, "transfer": !opt.NoTransfer,
	}, r.started, nil, map[string]any{"remote_version": remoteVersion(init)})
	if r.dns != nil {
		r.record("remote_dns_start", map[string]any{"allow_hosts": opt.RemoteDNSAllowHosts, "deny_hosts": opt.RemoteDNSDenyHosts}, time.Now(), nil, nil)
	}
	if r.forwards.Enabled() {
		if st, err := r.forwards.Status(forward.StatusInput{}); err == nil {
			for _, f := range st.Forwards {
				r.record("forward_open", map[string]any{"direction": f.Direction}, time.Now(), nil, forwardResult(f))
			}
		}
	}
}

// recordStop records the end of the relay: the forwards still open, remote-dns and the connection.
func (r *Relay) recordStop() {
	if r.cs.Load() == nil {
		return // the connection was never established
	}
	if r.forwards.Enabled() {
		if st, err := r.forwards.Status(forward.StatusInput{}); err == nil {
			for _, f := range st.Forwards {
				r.record("forward_close", map[string]any{"forward_id": f.ForwardID}, time.Now(), nil, map[string]any{"reason": "session ended", "direction": f.Direction})
			}
		}
	}
	if r.dns != nil {
		r.record("remote_dns_stop", nil, time.Now(), nil, nil)
	}
	r.mu.Lock()
	recorded, at, lostErr := r.lost, r.connAt, r.lostErr
	r.lost = true
	r.mu.Unlock()
	switch {
	case recorded:
	case lostErr != nil:
		r.record("disconnect", nil, at, lostErr, map[string]any{"reason": "lost"})
	default:
		r.record("disconnect", nil, at, nil, map[string]any{"reason": "closed"})
	}
}

// noteLost remembers that the connection to the target ended by itself (without --reconnect), for
// the record that the end of the relay writes.
func (r *Relay) noteLost(err error) {
	r.mu.Lock()
	if !r.closed && r.lostErr == nil {
		r.lostErr = err
	}
	r.mu.Unlock()
}

// forwardSkipped records a remote forward that could not listen on the target again.
func (r *Relay) forwardSkipped(f forward.Info, err error) {
	log.Printf("bridge: forward %d (remote %s:%d) could not listen on the target again and is skipped: %v", f.ForwardID, f.ListenAddress, f.ListenPort, err)
	r.record("forward_relisten", map[string]any{"forward_id": f.ForwardID, "listen_address": f.ListenAddress, "listen_port": f.ListenPort}, time.Now(), err, nil)
}
