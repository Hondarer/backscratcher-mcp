//go:build !windows

package tools

// runWindowsTestService runs only on Windows, where the test binary is registered
// as a service. Other systems never pass windowsTestServiceArg.
func runWindowsTestService(_ []string) int { return 1 }
