//go:build !linux && !darwin && !windows

package term

// PromptPassword never prompts on platforms without terminal support here; ok is false.
func PromptPassword(string) (string, bool, error) { return "", false, nil }

// PromptLine never prompts on platforms without terminal support here; ok is false.
func PromptLine(string, bool) (string, bool, error) { return "", false, nil }
