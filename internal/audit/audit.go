// Package audit records backscratcher operations to daily JSON Lines files: the tool calls on the
// target, and the operations of bridge and session on the local machine (OpenLocal).
// It never writes to standard output, which is reserved for MCP JSON-RPC.
package audit

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

// keepDays is the number of previous daily log files retained alongside today's file.
const keepDays = 5

// keepGenerations is the number of numbered size-rotation files kept per day (<base>-DAY.1<ext> .. .N<ext>).
const keepGenerations = 5

// DefaultMaxBytes is the size at which a daily log file rotates when no limit is given (50 MiB).
const DefaultMaxBytes int64 = 50 << 20

// warnInterval is the minimum time between two write-error warnings on standard error.
const warnInterval = time.Minute

const dateLayout = "2006-01-02"

// Redactor is implemented by tool input types that scrub sensitive fields (such as file contents or passwords) before logging.
type Redactor interface {
	AuditArgs() any
}

// Summarizer is implemented by tool output types that report a short result for the audit log
// (for example an exit code). The summary must not contain secrets or bulk content.
type Summarizer interface {
	AuditSummary() map[string]any
}

// Call describes one tool invocation or confirmation request.
type Call struct {
	ID       int64 // from NextCallID; 0 allocates a new one
	Name     string
	Args     any
	Duration time.Duration
	IsError  bool
	Err      error
	Result   map[string]any // optional summary, recorded as "result" when non-empty
}

// Logger writes daily JSON Lines audit logs. Every record carries the session_id and pid of the process.
type Logger struct {
	l         *slog.Logger
	sessionID string
	calls     atomic.Int64
	// opKey and msg name the operation field and the message of Record: "tool" and "tool_call" for
	// the target, "operation" and "operation" for the local log of bridge and session (OpenLocal).
	opKey, msg string

	mu   sync.RWMutex
	mask func(string) string
}

// Open creates a logger that rotates at DefaultMaxBytes; see OpenMax.
func Open(path string) (*Logger, error) { return OpenMax(path, DefaultMaxBytes) }

// OpenMax creates a logger that appends to daily files derived from path (e.g., audit-2026-10-31.log
// in local time). Besides today's files it keeps those of the keepDays most recent earlier days that
// have files, and removes older ones. An empty path disables logging.
// A file that reaches maxBytes rotates to numbered siblings of the same day (audit-2026-10-31.1.log
// .. .5.log); zero means no size limit.
//
// Each record opens, appends a single line, and closes the file so concurrent backscratcher
// processes can share daily files without coordination.
func OpenMax(path string, maxBytes int64) (*Logger, error) {
	return open(path, maxBytes, time.Now, os.Stderr)
}

func newSessionID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand does not fail in practice; fall back to a time-based value.
		return fmt.Sprintf("%032x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func newLogger(h slog.Handler) *Logger {
	a := &Logger{sessionID: newSessionID(), opKey: "tool", msg: "tool_call"}
	a.l = slog.New(h).With(slog.String("session_id", a.sessionID), slog.Int("pid", os.Getpid()))
	return a
}

// OpenLocal creates the logger of the operations that bridge and session handle on the local
// machine. It writes the same daily files as OpenMax, names the operation of a record "operation"
// and adds attrs (such as the session name and the target) to every record.
func OpenLocal(path string, maxBytes int64, attrs ...any) (*Logger, error) {
	a, err := open(path, maxBytes, time.Now, os.Stderr)
	if err != nil {
		return nil, err
	}
	a.l = a.l.With(attrs...)
	a.opKey, a.msg = "operation", "operation"
	return a, nil
}

// DefaultLocalFile returns the OS-specific default path of the local log of bridge and session:
// $XDG_STATE_HOME or ~/.local/state on Linux (and other Unix systems), ~/Library/Logs on macOS,
// %LOCALAPPDATA% on Windows (~/.local/state when it is not set), each followed by
// backscratcher/bridge-audit.log. It returns "" when it needs the home directory and none is known.
func DefaultLocalFile() string {
	const name = "bridge-audit.log"
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "backscratcher", name)
		}
	case "darwin":
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, "Library", "Logs", "backscratcher", name)
		}
		return ""
	default:
		if d := os.Getenv("XDG_STATE_HOME"); d != "" {
			return filepath.Join(d, "backscratcher", name)
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "state", "backscratcher", name)
	}
	return ""
}

func open(path string, maxBytes int64, now func() time.Time, stderr io.Writer) (*Logger, error) {
	if path == "" {
		return newLogger(slog.DiscardHandler), nil
	}
	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		// A directory created here is owner-only (a DACL on Windows).
		if err := ownerdir.Ensure(dir); err != nil {
			return nil, err
		}
	} else if err == nil {
		// An existing directory (possibly shared, such as the one of a custom --log-file) is not
		// changed or refused; a weaker one is reported.
		if err := ownerdir.Verify(dir); err != nil {
			fmt.Fprintf(stderr, "warning: audit log directory is not private: %v\n", err)
		}
	} else {
		return nil, err
	}
	w := &dailyWriter{base: path, now: now, maxBytes: maxBytes, stderr: stderr}
	// Verify writability upfront.
	f, err := w.openFile(w.name(now().Format(dateLayout)))
	if err != nil {
		return nil, err
	}
	f.Close()
	return newLogger(slog.NewJSONHandler(w, nil)), nil
}

// Close is a no-op retained for symmetry with Open; files are closed after each write.
func (a *Logger) Close() error { return nil }

// SessionID returns the random identifier shared by every record of this process.
func (a *Logger) SessionID() string {
	if a == nil {
		return ""
	}
	return a.sessionID
}

// NextCallID returns the next call identifier of the session (monotonic, starting at 1). A confirmation
// request and the execution that follows it share session_id; the retry gets a new call_id.
func (a *Logger) NextCallID() int64 {
	if a == nil {
		return 0
	}
	return a.calls.Add(1)
}

// ProcessAttrs returns attributes describing the process owner and its SSH connection (when any),
// for the server_start event.
func ProcessAttrs() []any {
	var attrs []any
	if u, err := user.Current(); err == nil {
		attrs = append(attrs, "uid", u.Uid, "user", u.Username)
	} else {
		attrs = append(attrs, "uid", strconv.Itoa(os.Getuid()))
	}
	if c := os.Getenv("SSH_CONNECTION"); c != "" {
		attrs = append(attrs, "ssh_connection", c)
	}
	return attrs
}

// Event logs a lifecycle event such as server start or stop.
func (a *Logger) Event(msg string, attrs ...any) {
	if a == nil {
		return
	}
	if mask := a.masker(); mask != nil {
		msg = mask(msg)
		attrs = maskAttrs(attrs, mask)
	}
	a.l.Info(msg, attrs...)
}

// SetMask removes per-session credentials and redaction patterns from audit arguments, results and errors.
func (a *Logger) SetMask(mask func(string) string) {
	a.mu.Lock()
	a.mask = mask
	a.mu.Unlock()
}

func (a *Logger) masker() func(string) string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.mask
}

// Tool logs a single tool invocation.
func (a *Logger) Tool(name string, args any, d time.Duration, isError bool, err error) {
	a.Record(Call{Name: name, Args: args, Duration: d, IsError: isError, Err: err})
}

// Record logs a tool invocation or confirmation request.
func (a *Logger) Record(c Call) {
	if a == nil {
		return
	}
	args := c.Args
	if r, ok := args.(Redactor); ok {
		args = r.AuditArgs()
	}
	var result any
	if len(c.Result) > 0 {
		result = c.Result
	}
	err := c.Err
	if mask := a.masker(); mask != nil {
		args = maskValue(args, mask)
		if result != nil {
			result = maskValue(result, mask)
		}
		if err != nil {
			err = errors.New(mask(err.Error()))
		}
	}
	id := c.ID
	if id == 0 {
		id = a.NextCallID()
	}
	attrs := []any{
		slog.String(a.opKey, c.Name),
		slog.Int64("call_id", id),
		slog.Any("args", args),
		slog.Int64("duration_ms", c.Duration.Milliseconds()),
		slog.Bool("is_error", c.IsError || err != nil),
	}
	if result != nil {
		attrs = append(attrs, slog.Any("result", result))
	}
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
	}
	a.l.Info(a.msg, attrs...)
}

// maskAttrs masks the values of slog key/value pairs and slog.Attr items, and a last string that has
// no value. Keys are not masked.
func maskAttrs(attrs []any, mask func(string) string) []any {
	out := make([]any, 0, len(attrs))
	for i := 0; i < len(attrs); i++ {
		switch v := attrs[i].(type) {
		case slog.Attr:
			out = append(out, slog.Any(v.Key, maskValue(v.Value.Any(), mask)))
		case string:
			if i+1 < len(attrs) {
				out = append(out, v, maskValue(attrs[i+1], mask))
				i++
			} else {
				out = append(out, mask(v))
			}
		default:
			out = append(out, v)
		}
	}
	return out
}

// maskValue applies mask to every string inside v: strings, errors, slices, maps (keys and values) and
// structs (through their JSON form, so field names follow the JSON tags).
func maskValue(v any, mask func(string) string) any {
	switch x := v.(type) {
	case nil, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, time.Duration, time.Time, json.Number:
		return v
	case string:
		return mask(x)
	case error:
		return mask(x.Error())
	case []string:
		out := make([]string, len(x))
		for i, s := range x {
			out[i] = mask(s)
		}
		return out
	case json.RawMessage:
		return json.RawMessage(mask(string(x)))
	}
	b, err := json.Marshal(v)
	if err != nil {
		return mask(fmt.Sprint(v))
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return mask(string(b))
	}
	return maskGeneric(generic, mask)
}

func maskGeneric(v any, mask func(string) string) any {
	switch x := v.(type) {
	case string:
		return mask(x)
	case []any:
		for i := range x {
			x[i] = maskGeneric(x[i], mask)
		}
		return x
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[mask(k)] = maskGeneric(e, mask)
		}
		return out
	}
	return v
}

// dailyWriter appends each slog record to the current day's log file.
type dailyWriter struct {
	mu       sync.Mutex
	base     string
	now      func() time.Time
	maxBytes int64
	stderr   io.Writer
	day      string    // last write date, used to prune old files once per day
	lastWarn time.Time // last write-error warning
}

// name inserts day before the file extension of base.
func (w *dailyWriter) name(day string) string { return w.numbered(day, 0) }

// numbered returns the file of generation gen of day: 0 is the current file, 1 the newest rotated one.
func (w *dailyWriter) numbered(day string, gen int) string {
	ext := filepath.Ext(w.base)
	s := strings.TrimSuffix(w.base, ext) + "-" + day
	if gen > 0 {
		s += "." + strconv.Itoa(gen)
	}
	return s + ext
}

// openFile opens name for appending. A file created here is restricted to the current user.
func (w *dailyWriter) openFile(name string) (*os.File, error) {
	_, statErr := os.Stat(name)
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	if errors.Is(statErr, fs.ErrNotExist) {
		if err := ownerdir.RestrictFile(name); err != nil {
			f.Close()
			return nil, err
		}
	}
	return f, nil
}

// rotate moves the day's current file to generation 1, shifting older generations up and dropping the
// one beyond keepGenerations. Errors are ignored: another process may be rotating too, and on Windows
// a file held open elsewhere cannot be renamed; the record is then appended to the current file.
func (w *dailyWriter) rotate(day string) {
	os.Remove(w.numbered(day, keepGenerations))
	for gen := keepGenerations - 1; gen >= 0; gen-- {
		os.Rename(w.numbered(day, gen), w.numbered(day, gen+1))
	}
}

func (w *dailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.write(p)
	if err != nil {
		// Never fail the tool call: warn on standard error, at most once per warnInterval.
		if now := w.now(); w.lastWarn.IsZero() || now.Sub(w.lastWarn) >= warnInterval {
			w.lastWarn = now
			fmt.Fprintf(w.stderr, "warning: audit log write failed: %v\n", err)
		}
	}
	return n, err
}

func (w *dailyWriter) write(p []byte) (int, error) {
	day := w.now().Format(dateLayout)
	if day != w.day {
		w.day = day
		w.prune(day)
	}
	name := w.name(day)
	if w.maxBytes > 0 {
		if fi, err := os.Stat(name); err == nil && fi.Size() > 0 && fi.Size()+int64(len(p)) > w.maxBytes {
			w.rotate(day)
		}
	}
	f, err := w.openFile(name)
	if err != nil {
		return 0, err
	}
	n, err := f.Write(p)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return n, err
}

// prune removes dated log files (<base>-YYYY-MM-DD<ext> and its numbered generations
// <base>-YYYY-MM-DD.N<ext>) older than the keepDays most recent days before today. Removal errors are
// ignored (another process may have removed the file or hold it open briefly on Windows) and retried
// on the next day's prune.
func (w *dailyWriter) prune(today string) {
	ext := filepath.Ext(w.base)
	prefix := filepath.Base(strings.TrimSuffix(w.base, ext)) + "-"
	entries, err := os.ReadDir(filepath.Dir(w.base))
	if err != nil {
		return
	}
	var days []string
	for _, e := range entries {
		n := e.Name()
		rest, ok := strings.CutPrefix(n, prefix)
		if e.IsDir() || !ok {
			continue
		}
		rest, ok = strings.CutSuffix(rest, ext)
		if !ok || len(rest) < len(dateLayout) {
			continue
		}
		day, gen := rest[:len(dateLayout)], rest[len(dateLayout):]
		if gen != "" {
			if g, ok := strings.CutPrefix(gen, "."); !ok || !isGeneration(g) {
				continue
			}
		}
		if _, err := time.Parse(dateLayout, day); err != nil || day == today || slices.Contains(days, day) {
			continue
		}
		days = append(days, day)
	}
	slices.Sort(days)
	slices.Reverse(days)
	for _, day := range days[min(keepDays, len(days)):] {
		for gen := 0; gen <= keepGenerations; gen++ {
			os.Remove(w.numbered(day, gen))
		}
	}
}

func isGeneration(s string) bool {
	g, err := strconv.Atoi(s)
	return err == nil && g >= 1 && g <= keepGenerations && strconv.Itoa(g) == s
}
