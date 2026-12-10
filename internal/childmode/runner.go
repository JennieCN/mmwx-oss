package childmode

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrUnitNotFound indicates that the requested systemd unit does not exist.
var ErrUnitNotFound = errors.New("systemd unit not found")

// CommandRunner abstracts external OS command execution for testability.
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// ExecRunner executes commands on the host OS via os/exec.
type ExecRunner struct{}

// Run executes name with args and returns combined stdout/stderr output.
func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.CombinedOutput()
}

// isUnitNotFoundOutput checks whether systemctl output or exit code indicates a missing unit.
func isUnitNotFoundOutput(out []byte, err error) bool {
	if err == nil {
		return false
	}
	lower := strings.ToLower(string(out) + " " + err.Error())
	return strings.Contains(lower, "could not be found") ||
		strings.Contains(lower, "not found") ||
		strings.Contains(lower, "does not exist") ||
		strings.Contains(lower, "not-found") ||
		strings.Contains(lower, "no such file or directory") ||
		strings.Contains(lower, "exit status 4") ||
		strings.Contains(lower, "exit status 5")
}

// runSystemctl executes `systemctl <action> <service>` and maps missing-unit errors to ErrUnitNotFound.
func runSystemctl(ctx context.Context, runner CommandRunner, action, service string) (string, error) {
	out, err := runner.Run(ctx, "systemctl", action, service)
	trimmed := strings.TrimSpace(string(out))
	if err != nil {
		if isUnitNotFoundOutput(out, err) {
			return trimmed, fmt.Errorf("%w: %s (%s)", ErrUnitNotFound, service, trimmed)
		}
		return trimmed, fmt.Errorf("systemctl %s %s failed: %w (%s)", action, service, err, trimmed)
	}
	return trimmed, nil
}
