package tools

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

const (
	// maxContainerInspect is how many running containers container_list inspects for health and
	// restart_count.
	maxContainerInspect = 50
	// defaultContainerTail is the default tail_lines of container_logs.
	defaultContainerTail = 200
)

// containerNameRe is what a container ID or name may be. It also keeps the value from changing the
// request path.
var containerNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

// registerContainer defines container_list and container_logs.
func registerContainer(r *Registry, d *Deps) {
	add(r, groupAdmin, &mcp.Tool{
		Name:  "container_list",
		Title: "List containers",
		Description: "List containers through the Docker or Podman Engine API (GET requests only) with id, names, image, state, status, health, restart_count, created, ports and labels, " +
			"and the runtime (docker or podman) and API version. all includes stopped containers; filter matches names and image by substring. " +
			"socket is a Unix socket path or on Windows a named pipe (//./pipe/docker_engine); by default on Linux/macOS the first existing of /var/run/docker.sock, /run/podman/podman.sock, $XDG_RUNTIME_DIR/podman/podman.sock and ~/.docker/run/docker.sock, and on Windows //./pipe/docker_engine. " +
			"Access to the socket is equivalent to root on the host. Use container_logs for the logs of one container.",
		Annotations: readOnly(),
	}, d.containerList)
	add(r, groupAdmin, &mcp.Tool{
		Name:  "container_logs",
		Title: "Container logs",
		Description: "Read the logs of one container through the Docker or Podman Engine API (GET requests only): the last tail_lines lines (default 200, at most 10000) from both stdout and stderr, labeled by stream in output (omitted with a TTY), " +
			"optionally from since to until (30m, 2h, 1d, 2026-10-30 09:00 or RFC 3339) and selected by grep (Go RE2, case-insensitive unless case_sensitive). timestamps adds time to each line. " +
			"container is an ID (a leading part is enough) or a name; see container_list. When the output limit is exceeded the oldest lines are dropped and truncated is set.",
		Annotations: readOnly(),
	}, d.containerLogs)
}

// ContainerListInput is the input of container_list.
type ContainerListInput struct {
	Socket string `json:"socket,omitempty" jsonschema:"Engine API endpoint: a Unix socket path or on Windows a named pipe such as //./pipe/docker_engine (default: the first existing of /var/run/docker.sock, /run/podman/podman.sock, $XDG_RUNTIME_DIR/podman/podman.sock, ~/.docker/run/docker.sock; Windows: //./pipe/docker_engine)"`
	All    bool   `json:"all,omitempty" jsonschema:"also list stopped containers (default false)"`
	Filter string `json:"filter,omitempty" jsonschema:"case-insensitive substring of a container name or image"`
}

// HandlerChecks reports that the handler checks the engine endpoint.
func (ContainerListInput) HandlerChecks() handlerChecks { return handlerChecks{sockets: true} }

// Container is one container of container_list.
type Container struct {
	ID           string            `json:"id" jsonschema:"first 12 characters of the container ID"`
	Names        []string          `json:"names"`
	Image        string            `json:"image"`
	State        string            `json:"state,omitempty" jsonschema:"running, exited, paused, created, ..."`
	Status       string            `json:"status,omitempty" jsonschema:"the engine's status text (for example Up 3 hours)"`
	Health       string            `json:"health,omitempty" jsonschema:"healthy, unhealthy or starting; only for running containers with a health check, among the first 50 running containers"`
	RestartCount *int              `json:"restart_count,omitempty" jsonschema:"restarts by the engine; only for the first 50 running containers"`
	Created      string            `json:"created,omitempty" jsonschema:"creation time (RFC 3339, UTC)"`
	Ports        []string          `json:"ports,omitempty" jsonschema:"published and exposed ports, such as 0.0.0.0:8080->80/tcp"`
	Labels       map[string]string `json:"labels,omitempty"`
}

// ContainerListOutput is the output of container_list.
type ContainerListOutput struct {
	Containers      []Container `json:"containers"`
	Runtime         string      `json:"runtime" jsonschema:"docker or podman, from the engine's /version"`
	APIVersion      string      `json:"api_version,omitempty"`
	Socket          string      `json:"socket" jsonschema:"the endpoint that was used"`
	PageLimitReason string      `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool        `json:"truncated,omitempty" jsonschema:"stopped at the output limit; narrow the list with filter"`
}

// AuditSummary reports how many containers were returned.
func (o ContainerListOutput) AuditSummary() map[string]any {
	return map[string]any{"containers": len(o.Containers), "runtime": o.Runtime}
}

// engineJSON sends GET path and decodes a 200 response into v.
func engineJSON(ctx context.Context, socket, path string, query url.Values, v any) error {
	res, err := engineGet(ctx, socket, path, query)
	if err != nil {
		return err
	}
	if res.status != http.StatusOK {
		return fmt.Errorf("container engine %s: %d %s", path, res.status, engineMessage(res.body))
	}
	if res.truncated {
		return failure.Errorf(failure.Limit, "container engine %s: response larger than %d MiB", path, engineBodyLimit>>20)
	}
	if err := json.Unmarshal(res.body, v); err != nil {
		return fmt.Errorf("container engine %s: unexpected response: %w", path, err)
	}
	return nil
}

// engineVersion returns the runtime name and API version of the engine.
func engineVersion(ctx context.Context, socket string) (runtimeName, api string, err error) {
	var v struct {
		APIVersion string `json:"ApiVersion"`
		Platform   struct {
			Name string `json:"Name"`
		} `json:"Platform"`
		Components []struct {
			Name string `json:"Name"`
		} `json:"Components"`
	}
	if err := engineJSON(ctx, socket, "/version", nil, &v); err != nil {
		return "", "", err
	}
	runtimeName = "docker"
	names := []string{v.Platform.Name}
	for _, c := range v.Components {
		names = append(names, c.Name)
	}
	for _, n := range names {
		if strings.Contains(strings.ToLower(n), "podman") {
			runtimeName = "podman"
		}
	}
	return runtimeName, v.APIVersion, nil
}

func (d *Deps) containerList(ctx context.Context, _ *mcp.CallToolRequest, in ContainerListInput) (*mcp.CallToolResult, ContainerListOutput, error) {
	out := ContainerListOutput{Containers: []Container{}}
	socket, err := d.resolveEngineSocket(in.Socket)
	if err != nil {
		return nil, out, err
	}
	out.Socket = socket
	ctx, cancel := context.WithTimeout(ctx, d.Cfg.DefaultTimeout)
	defer cancel()
	if out.Runtime, out.APIVersion, err = engineVersion(ctx, socket); err != nil {
		return nil, out, err
	}
	q := url.Values{}
	if in.All {
		q.Set("all", "true")
	}
	var raw []struct {
		ID      string            `json:"Id"`
		Names   []string          `json:"Names"`
		Image   string            `json:"Image"`
		State   string            `json:"State"`
		Status  string            `json:"Status"`
		Created int64             `json:"Created"`
		Labels  map[string]string `json:"Labels"`
		Ports   []struct {
			IP          string `json:"IP"`
			PrivatePort int    `json:"PrivatePort"`
			PublicPort  int    `json:"PublicPort"`
			Type        string `json:"Type"`
		} `json:"Ports"`
	}
	if err := engineJSON(ctx, socket, "/containers/json", q, &raw); err != nil {
		return nil, out, err
	}
	filter := strings.ToLower(in.Filter)
	var list []Container
	inspected := 0
	for _, c := range raw {
		ct := Container{ID: c.ID, Image: c.Image, State: c.State, Status: c.Status, Labels: c.Labels, Names: []string{}}
		if len(ct.ID) > 12 {
			ct.ID = ct.ID[:12]
		}
		for _, n := range c.Names {
			ct.Names = append(ct.Names, strings.TrimPrefix(n, "/"))
		}
		if filter != "" && !strings.Contains(strings.ToLower(strings.Join(ct.Names, " ")+" "+ct.Image), filter) {
			continue
		}
		if c.Created > 0 {
			ct.Created = time.Unix(c.Created, 0).UTC().Format(time.RFC3339)
		}
		for _, p := range c.Ports {
			s := fmt.Sprintf("%d/%s", p.PrivatePort, p.Type)
			if p.PublicPort != 0 {
				ip := p.IP
				if ip == "" {
					ip = "0.0.0.0"
				}
				s = fmt.Sprintf("%s:%d->%s", ip, p.PublicPort, s)
			}
			ct.Ports = append(ct.Ports, s)
		}
		if c.State == "running" && inspected < maxContainerInspect {
			inspected++
			// Health and restarts come from a per-container inspect. A failure leaves them out.
			var info struct {
				RestartCount int `json:"RestartCount"`
				State        struct {
					Health *struct {
						Status string `json:"Status"`
					} `json:"Health"`
				} `json:"State"`
			}
			if err := engineJSON(ctx, socket, "/containers/"+c.ID+"/json", nil, &info); err == nil {
				ct.RestartCount = &info.RestartCount
				if info.State.Health != nil {
					ct.Health = info.State.Health.Status
				}
			} else if ctx.Err() != nil {
				return nil, out, ctx.Err()
			}
		}
		list = append(list, ct)
	}
	out.Containers, out.Truncated, _, out.PageLimitReason = pageSlice(list, 0, 0, d.Cfg.MaxOutputBytes)
	return nil, out, nil
}

// ContainerLogsInput is the input of container_logs.
type ContainerLogsInput struct {
	Socket        string `json:"socket,omitempty" jsonschema:"Engine API endpoint, as for container_list"`
	Container     string `json:"container" jsonschema:"container ID (a leading part is enough) or name; see container_list"`
	TailLines     int    `json:"tail_lines,omitempty" jsonschema:"number of last lines (default 200, max 10000; larger values are an error); grep selects within them"`
	Since         string `json:"since,omitempty" jsonschema:"only lines at or after this time: relative (30m, 2h, 1d), 2026-10-30 09:00 or RFC 3339"`
	Until         string `json:"until,omitempty" jsonschema:"only lines at or before this time (same formats as since)"`
	Grep          string `json:"grep,omitempty" jsonschema:"Go RE2 regular expression selecting lines (no lookaround or backreferences)"`
	CaseSensitive bool   `json:"case_sensitive,omitempty" jsonschema:"match grep case-sensitively (default false)"`
	Timestamps    bool   `json:"timestamps,omitempty" jsonschema:"add the time the engine recorded to each line (time)"`
	Charset       string `json:"charset,omitempty" jsonschema:"encoding of the log text: auto (default: per line UTF-8 if valid, else host code page), utf-8, system, or a charset name (shift_jis, ...)"`
	MaxLineBytes  int    `json:"max_line_bytes,omitempty" jsonschema:"clip each returned line to this many bytes (default 500; max half the server output limit, larger values are an error)"`
}

// HandlerChecks reports that the handler checks the engine endpoint.
func (ContainerLogsInput) HandlerChecks() handlerChecks { return handlerChecks{sockets: true} }

// ContainerLogLine is one line of container_logs.
type ContainerLogLine struct {
	Stream string `json:"stream,omitempty" jsonschema:"stdout, stderr (or stdin if present); omitted for a container with a TTY, whose streams are not separated"`
	Time   string `json:"time,omitempty" jsonschema:"time recorded by the engine (RFC 3339), with timestamps"`
	Text   string `json:"text"`
}

// ContainerLogsOutput is the output of container_logs.
type ContainerLogsOutput struct {
	Lines     []ContainerLogLine `json:"lines"`
	Truncated bool               `json:"truncated,omitempty" jsonschema:"the oldest lines were dropped to fit the output limit"`
}

// AuditSummary reports how many lines were returned.
func (o ContainerLogsOutput) AuditSummary() map[string]any {
	return map[string]any{"lines": len(o.Lines)}
}

func (d *Deps) containerLogs(ctx context.Context, _ *mcp.CallToolRequest, in ContainerLogsInput) (*mcp.CallToolResult, ContainerLogsOutput, error) {
	out := ContainerLogsOutput{Lines: []ContainerLogLine{}}
	if in.Container == "" {
		return nil, out, failure.Errorf(failure.Invalid, "container is required (ID or name; see container_list)")
	}
	if !containerNameRe.MatchString(in.Container) {
		return nil, out, failure.Errorf(failure.Invalid, "invalid container %q (use an ID or a name; see container_list)", in.Container)
	}
	tail, err := boundedArg("tail_lines", in.TailLines, defaultContainerTail, maxTailLines, "")
	if err != nil {
		return nil, out, err
	}
	lineMax, err := d.lineBytesArg(in.MaxLineBytes, math.MaxInt)
	if err != nil {
		return nil, out, err
	}
	re, err := compileGrep(in.Grep, in.CaseSensitive)
	if err != nil {
		return nil, out, err
	}
	ch, err := readCharset(in.Charset)
	if err != nil {
		return nil, out, err
	}
	q := url.Values{"stdout": {"1"}, "stderr": {"1"}}
	q.Set("tail", strconv.Itoa(tail))
	var since, until time.Time
	if in.Since != "" {
		if since, err = parseSince(in.Since); err != nil {
			return nil, out, fmt.Errorf("since: %w", err)
		}
		q.Set("since", engineTime(since))
	}
	if in.Until != "" {
		if until, err = parseSince(in.Until); err != nil {
			return nil, out, fmt.Errorf("until: %w", err)
		}
		q.Set("until", engineTime(until))
	}
	if !since.IsZero() && !until.IsZero() && since.After(until) {
		return nil, out, failure.Errorf(failure.Invalid, "since is after until")
	}
	if in.Timestamps {
		q.Set("timestamps", "1")
	}
	socket, err := d.resolveEngineSocket(in.Socket)
	if err != nil {
		return nil, out, err
	}
	ctx, cancel := context.WithTimeout(ctx, d.Cfg.DefaultTimeout)
	defer cancel()

	// A container with a TTY has no stream headers, so look at its configuration first. The
	// inspect also resolves a leading part of the ID.
	var info struct {
		ID     string `json:"Id"`
		Config struct {
			Tty bool `json:"Tty"`
		} `json:"Config"`
	}
	res, err := engineGet(ctx, socket, "/containers/"+in.Container+"/json", nil)
	if err != nil {
		return nil, out, err
	}
	switch {
	case res.status == http.StatusNotFound:
		return nil, out, failure.Errorf(failure.Missing, "container %q not found (see container_list)", in.Container)
	case res.status != http.StatusOK:
		return nil, out, fmt.Errorf("container engine inspect: %d %s", res.status, engineMessage(res.body))
	}
	if err := json.Unmarshal(res.body, &info); err != nil {
		return nil, out, fmt.Errorf("container engine inspect: unexpected response: %w", err)
	}
	res, err = engineGet(ctx, socket, "/containers/"+info.ID+"/logs", q)
	if err != nil {
		return nil, out, err
	}
	if res.status != http.StatusOK {
		return nil, out, fmt.Errorf("container engine logs: %d %s", res.status, engineMessage(res.body))
	}
	if res.truncated {
		// The part that was read is the oldest, not the newest lines.
		return nil, out, failure.Errorf(failure.Limit, "container engine logs: response larger than %d MiB; ask for less with tail_lines or since", engineBodyLimit>>20)
	}
	lines := parseEngineLogs(res.body, info.Config.Tty, ch, in.Timestamps, lineMax, re)
	if ctx.Err() != nil {
		return nil, out, ctx.Err()
	}
	out.Lines, out.Truncated = keepNewest(lines, d.Cfg.MaxOutputBytes)
	return nil, out, nil
}

// engineTime writes a time the way the Engine API reads since and until: Unix seconds with a fraction.
func engineTime(t time.Time) string {
	return fmt.Sprintf("%d.%09d", t.Unix(), t.Nanosecond())
}

// keepNewest returns the newest lines whose JSON fits in limit bytes (negative: no limit), and
// whether older lines were dropped. The newest line is always kept.
func keepNewest(lines []ContainerLogLine, limit int) ([]ContainerLogLine, bool) {
	if limit < 0 {
		return lines, false
	}
	left := limit
	start := len(lines)
	for i := len(lines) - 1; i >= 0; i-- {
		b, _ := json.Marshal(lines[i])
		if start < len(lines) && len(b)+1 > left {
			break
		}
		left -= len(b) + 1
		start = i
	}
	return lines[start:], start > 0
}

// parseEngineLogs splits the body of a logs response into lines. A body with stream headers
// (8 bytes: stream type 0, 1 or 2, three zero bytes and a big-endian length) is split by frame and
// a line is completed in the stream it started in; a TTY body is plain text.
func parseEngineLogs(body []byte, tty bool, ch textenc.Choice, timestamps bool, lineMax int, re *regexp.Regexp) []ContainerLogLine {
	var lines []ContainerLogLine
	emit := func(stream string, raw []byte) {
		raw = bytes.TrimSuffix(raw, []byte("\r"))
		var tm string
		if timestamps {
			if i := bytes.IndexByte(raw, ' '); i > 0 {
				if _, err := time.Parse(time.RFC3339Nano, string(raw[:i])); err == nil {
					tm, raw = string(raw[:i]), raw[i+1:]
				}
			}
		}
		text, _ := ch.DecodeLine(raw)
		if re != nil && !re.MatchString(text) {
			return
		}
		lines = append(lines, ContainerLogLine{Stream: stream, Time: tm, Text: clipBytes([]byte(text), lineMax)})
	}
	pending := map[string][]byte{}
	feed := func(stream string, data []byte) {
		buf := append(pending[stream], data...)
		for {
			i := bytes.IndexByte(buf, '\n')
			if i < 0 {
				break
			}
			emit(stream, buf[:i])
			buf = buf[i+1:]
		}
		pending[stream] = append([]byte(nil), buf...)
	}
	if tty || !looksMultiplexed(body) {
		feed("", body)
	} else {
		for len(body) >= 8 {
			size := int(binary.BigEndian.Uint32(body[4:8]))
			stream := map[byte]string{0: "stdin", 1: "stdout", 2: "stderr"}[body[0]]
			body = body[8:]
			if size > len(body) {
				size = len(body)
			}
			feed(stream, body[:size])
			body = body[size:]
		}
	}
	for _, stream := range []string{"", "stdin", "stdout", "stderr"} {
		if rest := pending[stream]; len(rest) > 0 {
			emit(stream, rest)
		}
	}
	return lines
}

// looksMultiplexed reports whether body starts with a stream header (an empty body does not).
func looksMultiplexed(body []byte) bool {
	return len(body) >= 8 && body[0] <= 2 && body[1] == 0 && body[2] == 0 && body[3] == 0
}
