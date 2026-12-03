//go:build linux || windows

package tools

import (
	"slices"
	"testing"
)

func TestAdminCommand(t *testing.T) {
	for _, tc := range []struct {
		name     string
		sudo     bool
		euid     int
		programs []string
		text     string
	}{
		{"plain", false, 1000, []string{"systemctl"}, "systemctl --no-pager status -- nginx"},
		{"sudo as a user", true, 1000, []string{"sudo", "systemctl"}, "sudo -n -- systemctl --no-pager status -- nginx"},
		{"sudo as root starts no sudo", true, 0, []string{"systemctl"}, "systemctl --no-pager status -- nginx"},
	} {
		programs, text := adminCommand([]string{"systemctl", "--no-pager", "status", "--", "nginx"}, tc.sudo, tc.euid)
		if !slices.Equal(programs, tc.programs) || text != tc.text {
			t.Errorf("%s: programs=%q text=%q", tc.name, programs, text)
		}
	}
}
