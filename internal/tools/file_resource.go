package tools

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// FileResourcePrefix is the start of the URI of a file resource, backscratcher://file/{path}.
// {path} is the absolute path with every reserved character (including "/") escaped as %XX.
const FileResourcePrefix = "backscratcher://file/"

// fileResourceTemplate is the URI template of file resources.
const fileResourceTemplate = FileResourcePrefix + "{path}"

// resourceReadName is the operation name of a file resource read in the audit log.
const resourceReadName = "resources/read"

// fileMIME maps extensions to the MIME type of a file resource, text or binary. It is a fixed table
// so that the type does not depend on the operating system's registry.
var fileMIME = map[string]string{
	".json": "application/json", ".md": "text/markdown", ".markdown": "text/markdown",
	".html": "text/html", ".htm": "text/html", ".xml": "application/xml", ".csv": "text/csv",
	".yaml": "application/yaml", ".yml": "application/yaml", ".toml": "application/toml",
	".css": "text/css", ".js": "text/javascript", ".sh": "text/x-shellscript", ".py": "text/x-python",
	".go": "text/x-go", ".c": "text/x-c", ".h": "text/x-c", ".java": "text/x-java", ".sql": "application/sql",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".pdf": "application/pdf", ".zip": "application/zip", ".gz": "application/gzip", ".tar": "application/x-tar",
}

// FileResourcePath returns the path a file resource URI names.
func FileResourcePath(uri string) (string, error) {
	rest, ok := strings.CutPrefix(uri, FileResourcePrefix)
	if !ok {
		return "", failure.Errorf(failure.Invalid, "not a file resource URI: %s", uri)
	}
	p, err := url.PathUnescape(rest)
	if err != nil {
		return "", failure.Errorf(failure.Invalid, "bad escape in the URI: %w", err)
	}
	if p == "" || strings.ContainsRune(p, 0) || !filepath.IsAbs(p) {
		return "", failure.Errorf(failure.Invalid, "the path must be absolute (got %q)", p)
	}
	return p, nil
}

// FileResourceURI returns the URI of a file resource for an absolute path. Every byte but the
// unreserved characters of RFC 3986 is escaped, since {path} of the template matches only those
// and %XX (a ":" or "\\" of a Windows path too). It builds the URI for tests and clients; the
// server itself only parses file resource URIs.
func FileResourceURI(path string) string {
	var sb strings.Builder
	sb.WriteString(FileResourcePrefix)
	for i := 0; i < len(path); i++ {
		c := path[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~' {
			sb.WriteByte(c)
		} else {
			fmt.Fprintf(&sb, "%%%02X", c)
		}
	}
	return sb.String()
}

// registerFileResource adds the file resource template when fs_read is exposed.
func registerFileResource(s *mcp.Server, d *Deps) {
	if !d.Enabled("fs_read") {
		return
	}
	s.AddResourceTemplate(&mcp.ResourceTemplate{
		Name:  "file",
		Title: "File on the target",
		Description: "Read a file of the target as fs_read does, subject to the same policy, output limit and redaction. " +
			"{path} is the absolute path with \"/\" and other reserved characters escaped as %XX (for example backscratcher://file/%2Fetc%2Fhostname). " +
			"UTF-8 text is returned as text, anything else as a blob. A result cut at the output limit has _meta.truncated=true; use fs_read with offset to read on.",
		URITemplate: fileResourceTemplate,
	}, d.readFileResource)
}

// readFileResource reads a file for resources/read through the checks fs_read applies: the policy
// read check, the path and file type checks, the output limit, redaction and the audit log. A tool
// that needs the user's confirmation cannot be read this way, because resources have no
// confirmation round trip.
func (d *Deps) readFileResource(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	start := time.Now()
	callID := d.Audit.NextCallID()
	uri := req.Params.URI
	res, err := d.fileResource(ctx, req, uri)
	if err != nil && (d.Proxy != nil || d.Policy.Redacting()) {
		if masked := d.redact(err.Error()); masked != err.Error() {
			err = failure.Cause(err).Wrap(errors.New(masked))
			d.event(ctx, req, logEvent{kind: EventRedaction, level: "info", tool: resourceReadName, message: "text in the error matched a redaction pattern and was replaced"})
		}
	}
	d.Audit.Record(audit.Call{ID: callID, Name: resourceReadName, Args: uri, Duration: time.Since(start), Err: err})
	return res, err
}

func (d *Deps) fileResource(ctx context.Context, req *mcp.ReadResourceRequest, uri string) (*mcp.ReadResourceResult, error) {
	path, err := FileResourcePath(uri)
	if err != nil {
		return nil, err
	}
	in := FsReadInput{Path: path}
	if err := d.checkPolicy(in); err != nil {
		d.event(ctx, req, logEvent{kind: EventPolicyDenied, level: "warning", tool: resourceReadName, message: err.Error()})
		return nil, err
	}
	if d.Policy.NeedsConfirm(policy.Tool{Name: "fs_read", Group: groupFiles, ReadOnly: true}) {
		err := failure.Errorf(failure.Denied, "policy: fs_read requires confirmation by the user (--confirm), which a resource read cannot ask for; use the fs_read tool")
		d.event(ctx, req, logEvent{kind: EventPolicyDenied, level: "warning", tool: resourceReadName, message: err.Error()})
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// The file is opened once. The bytes the resource returns decide between text and blob, and the
	// same open file is then read as fs_read reads it.
	f, info, err := openRegular(path, "fs_read")
	if err != nil {
		return nil, fileResourceError(uri, err)
	}
	defer f.Close()
	text, err := d.bodyIsText(f)
	if err != nil {
		return nil, fileResourceError(uri, err)
	}
	if text {
		in.ContentEncoding, in.Charset = "text", "utf-8"
	} else {
		in.ContentEncoding = "base64"
	}
	out, err := d.readOpenFile(ctx, f, info, in)
	if err != nil {
		return nil, fileResourceError(uri, err)
	}
	if text && d.Policy.Redacting() {
		var changed bool
		if _, out, changed = redactOutputChanged(d, nil, out); changed {
			d.event(ctx, req, logEvent{kind: EventRedaction, level: "info", tool: resourceReadName, message: "text in the file matched a redaction pattern and was replaced"})
		}
	}
	c := &mcp.ResourceContents{URI: uri}
	if text {
		c.MIMEType = fileMIME[strings.ToLower(filepath.Ext(path))]
		if c.MIMEType == "" || !strings.HasPrefix(c.MIMEType, "text/") && !isTextType(c.MIMEType) {
			c.MIMEType = "text/plain"
		}
		c.Text = out.Content
	} else {
		if c.MIMEType = fileMIME[strings.ToLower(filepath.Ext(path))]; c.MIMEType == "" {
			c.MIMEType = "application/octet-stream"
		}
		if c.Blob, err = base64.StdEncoding.DecodeString(out.Content); err != nil {
			return nil, err
		}
	}
	res := &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{c}}
	if out.Truncated || !out.EOF {
		// The content is not changed to say so; the flag is in _meta of the result and of the content.
		d.event(ctx, req, logEvent{kind: EventOutputLimit, level: "info", tool: resourceReadName, message: "the file was cut at the output limit; use fs_read with offset to read on"})
		c.Meta = mcp.Meta{"truncated": true}
		res.Meta = mcp.Meta{"truncated": true}
	}
	return res, nil
}

// isTextType reports whether a MIME type of the table is text although it does not start with "text/".
func isTextType(m string) bool {
	switch m {
	case "application/json", "application/xml", "application/yaml", "application/toml", "application/sql":
		return true
	}
	return false
}

// fileResourceError turns a failure to read into the error of resources/read: a path that does not
// exist is "resource not found", anything else (a directory, a device, no permission) is an error with its reason.
func fileResourceError(uri string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return mcp.ResourceNotFoundError(uri)
	}
	return err
}

// bodyIsText reports whether the body of the file that a resource read returns, up to the output
// limit after a UTF-8 byte order mark, is text: valid UTF-8 without NUL bytes. A character cut at
// the end of the body is completed by up to 3 more bytes of the file; one that the end of the
// file cuts is not valid.
func (d *Deps) bodyIsText(f *os.File) (bool, error) {
	var bom [3]byte
	start := int64(0)
	if n, _ := f.ReadAt(bom[:], 0); n == len(bom) && bom == [3]byte{0xEF, 0xBB, 0xBF} {
		start = int64(len(bom))
	}
	buf := make([]byte, d.Cfg.MaxOutputBytes)
	n, err := f.ReadAt(buf, start)
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	atEOF := errors.Is(err, io.EOF)
	body := buf[:n]
	if bytes.IndexByte(body, 0) >= 0 {
		return false, nil
	}
	tail := textenc.IncompleteTail(body)
	if !utf8.Valid(body[:n-tail]) {
		return false, nil
	}
	if tail == 0 {
		return true, nil
	}
	if atEOF {
		return false, nil // the file ends inside a character
	}
	var more [utf8.UTFMax - 1]byte
	m, err := f.ReadAt(more[:], start+int64(n))
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	r, size := utf8.DecodeRune(append(body[n-tail:n:n], more[:m]...))
	return r != utf8.RuneError || size > 1, nil
}
