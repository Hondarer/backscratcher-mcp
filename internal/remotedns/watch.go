package remotedns

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// watchEnv selects the hidden cleanup watcher. The value is pid;rule;route (route is 0 or 1).
const watchEnv = "BACKSCRATCHER_REMOTE_DNS_WATCH"

// errWatchSpec is returned when watchEnv is set but the value is not a valid specification.
var errWatchSpec = errors.New("invalid remote DNS watch specification")

// ruleNamePattern is the uppercase GUID form formatRuleName writes. A semicolon cannot occur in it.
var ruleNamePattern = regexp.MustCompile(`^\{[0-9A-F]{8}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{12}\}$`)

// watchSpec is the parsed BACKSCRATCHER_REMOTE_DNS_WATCH value.
type watchSpec struct {
	pid   uint32
	rule  string
	route bool
}

// formatRuleName formats the NRPT subkey name add writes, so the watcher accepts the same names.
func formatRuleName(id [16]byte) string {
	return fmt.Sprintf("{%X-%X-%X-%X-%X}", id[0:4], id[4:6], id[6:8], id[8:10], id[10:16])
}

func formatWatchSpec(pid int, rule string, route bool) string {
	flag := "0"
	if route {
		flag = "1"
	}
	return fmt.Sprintf("%d;%s;%s", pid, rule, flag)
}

// parseWatchSpec accepts only a canonical pid (no sign, no leading zero), an uppercase GUID rule
// name, and a route flag of 0 or 1. Anything else is errWatchSpec.
func parseWatchSpec(s string) (watchSpec, error) {
	pidText, rest, ok := strings.Cut(s, ";")
	rule, routeText, ok2 := strings.Cut(rest, ";")
	if !ok || !ok2 || strings.Contains(routeText, ";") {
		return watchSpec{}, errWatchSpec
	}
	n, err := strconv.ParseUint(pidText, 10, 32)
	if err != nil || n == 0 || strconv.FormatUint(n, 10) != pidText {
		return watchSpec{}, errWatchSpec
	}
	if !ruleNamePattern.MatchString(rule) {
		return watchSpec{}, errWatchSpec
	}
	var route bool
	switch routeText {
	case "0":
	case "1":
		route = true
	default:
		return watchSpec{}, errWatchSpec
	}
	return watchSpec{pid: uint32(n), rule: rule, route: route}, nil
}
