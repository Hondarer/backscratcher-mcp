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
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// FileResourcePrefix is the start of the URI of a file resource, backscratcher://file/{path}.
// {path} is the absolute path with every reserved character (including "/") escaped as %XX.
const FileResourcePrefix = "backscratcher://file/"

// fileResourceTemplate is the URI template of file resources.
const fileResourceTemplate = FileResourcePrefix + "{path}"

// sniffBytes is how much of a file decides between text and blob.
const sniffBytes = 8192

// resourceReadName is the operation name of a file resource read in the audit log.
const resourceReadName = "resources/read"

// fileMIME maps extensions to the MIME type of text a file resource returns. It is a fixed table so
// that the type does not depend on the operating system's registry.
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
		return "", fmt.Errorf("not a file resource URI: %s", uri)
	}
	p, err := url.PathUnescape(rest)
	if err != nil {
		return "", fmt.Errorf("bad escape in the URI: %w", err)
	}
	if p == "" || strings.ContainsRune(p, 0) || !filepath.IsAbs(p) {
		return "", fmt.Errorf("the path must be absolute (got %q)", p)
	}
	return p, nil
}

// FileResourceURI returns the URI of a file resource for an absolute path. Every byte but the
// unreserved characters of RFC 3986 is escaped, since {path} of the template matches only those
// and %XX (a ":" or "\\" of a Windows path too).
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
			err = errors.New(masked)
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
		err := errors.New("policy: fs_read requires confirmation by the user (--confirm), which a resource read cannot ask for; use the fs_read tool")
		d.event(ctx, req, logEvent{kind: EventPolicyDenied, level: "warning", tool: resourceReadName, message: err.Error()})
		return nil, err
	}
	text, err := looksLikeText(path)
	if err != nil {
		return nil, fileResourceError(uri, err)
	}
	if text {
		in.ContentEncoding, in.Charset = "text", "utf-8"
	} else {
		in.ContentEncoding = "base64"
	}
	_, out, err := d.fsRead(ctx, nil, in)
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

// looksLikeText reports whether the start of the file is UTF-8 text without NUL bytes. Anything
// that cannot be opened here is reported with the error that fs_read would give.
func looksLikeText(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if err := regularFile(path, info.Mode()); err != nil {
		return false, err
	}
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	buf := make([]byte, sniffBytes)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, err
	}
	buf = bytes.TrimPrefix(buf[:n], []byte("\xEF\xBB\xBF"))
	if n == sniffBytes {
		// A character cut at the end of the sample is not an error.
		for i := 0; i < utf8.UTFMax && len(buf) > 0 && !utf8.Valid(buf); i++ {
			buf = buf[:len(buf)-1]
		}
	}
	return utf8.Valid(buf) && !bytes.ContainsRune(buf, 0), nil
}
