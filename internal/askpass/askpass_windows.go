// Package askpass lets exec_sudo pass a password to sudo -A through backscratcher itself.
package askpass

import (
	"context"
	"errors"
	"strings"
)

// Serve does nothing on Windows, which has no exec_sudo.
func Serve() (ran bool, code int) { return false, 0 }

// Env fails on Windows, which has no sudo.
func Env(string) (map[string]string, func(), error) {
	return nil, nil, errors.New("sudo is not available on Windows")
}

// EnvContext fails on Windows, which has no sudo.
func EnvContext(context.Context, string) (map[string]string, func(), error) {
	return nil, nil, errors.New("sudo is not available on Windows")
}

// CheckPassword rejects a password that cannot be passed as one line.
func CheckPassword(password string) error {
	if strings.ContainsAny(password, "\r\n") {
		return errors.New("the password cannot contain a line break")
	}
	return nil
}
