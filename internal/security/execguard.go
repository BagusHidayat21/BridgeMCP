package security

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

var AllowedBins = map[string]bool{
	"git":    true,
	"rg":     true,
	"fd":     true,
	"fdfind": true,
	"pnpm":   true,
	"tsc":    true,
	"node":   true,
}

var safeEnvKeys = []string{
	"PATH", "HOME", "USERPROFILE", "SystemRoot", "PATHEXT",
	"LANG", "LC_ALL", "TMPDIR", "TEMP", "TMP",
}

const (
	maxOutputBytes = 256 * 1024
	maxConcurrent  = 3
)

var execSem = make(chan struct{}, maxConcurrent)

var blockedNodeFlags = []string{
	"-e", "--eval",
	"-p", "--print",
	"-r", "--require",
	"--import",
	"--loader",
	"--experimental-loader",
}

func matchesFlag(arg, flag string) bool {
	return arg == flag || strings.HasPrefix(arg, flag+"=")
}

func validateArgs(bin string, args []string) error {
	if bin == "git" {
		for _, a := range args {
			if matchesFlag(a, "-c") ||
				matchesFlag(a, "--config-env") ||
				matchesFlag(a, "--upload-pack") ||
				matchesFlag(a, "--exec") {
				return fmt.Errorf("blocked dangerous git flag: %s", a)
			}
		}
	}
	if bin == "node" {
		for _, a := range args {
			for _, f := range blockedNodeFlags {
				if matchesFlag(a, f) {
					return fmt.Errorf("blocked inline code execution flag for node: %s", a)
				}
			}
		}
	}
	return nil
}

func buildSafeEnv() []string {
	env := []string{"CI=true", "NO_COLOR=1", "TERM=dumb"}
	for _, k := range safeEnvKeys {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	rem := l.limit - l.buf.Len()
	if rem <= 0 {
		l.truncated = true
		return len(p), nil
	}
	if len(p) > rem {
		l.buf.Write(p[:rem])
		l.truncated = true
		return len(p), nil
	}
	return l.buf.Write(p)
}

// ExecResult describes the redacted result of SafeRunCommand.
type ExecResult struct {
	ExitCode   int    `json:"exitCode"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	Truncated  bool   `json:"truncated"`
	TimedOut   bool   `json:"timedOut"`
	DurationMs int64  `json:"durationMs"`
}

// SafeRunCommand executes an allowlisted binary with explicit args, no shell,
// isolated environment, concurrency limit, timeout, and output redaction.
func SafeRunCommand(parent context.Context, bin string, args []string, safeCwd string, timeoutMs int) (ExecResult, error) {
	if !AllowedBins[bin] {
		return ExecResult{}, fmt.Errorf("binary not allowed: %s", bin)
	}
	if err := validateArgs(bin, args); err != nil {
		return ExecResult{}, err
	}
	if timeoutMs < 1000 || timeoutMs > 60000 {
		timeoutMs = 20000
	}

	select {
	case execSem <- struct{}{}:
		defer func() { <-execSem }()
	default:
		return ExecResult{}, errors.New("too many concurrent commands running")
	}

	ctx, cancel := context.WithTimeout(parent, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = safeCwd
	cmd.Env = buildSafeEnv()
	cmd.WaitDelay = 3 * time.Second

	stdout := &limitedBuffer{limit: maxOutputBytes}
	stderr := &limitedBuffer{limit: maxOutputBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	start := time.Now()
	err := cmd.Run()
	dur := time.Since(start).Milliseconds()

	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else if !errors.Is(ctx.Err(), context.DeadlineExceeded) && !errors.Is(ctx.Err(), context.Canceled) {
			return ExecResult{}, err
		}
	}

	return ExecResult{
		ExitCode:   exitCode,
		Stdout:     RedactSecrets(stdout.buf.String()),
		Stderr:     RedactSecrets(stderr.buf.String()),
		Truncated:  stdout.truncated || stderr.truncated,
		TimedOut:   errors.Is(ctx.Err(), context.DeadlineExceeded),
		DurationMs: dur,
	}, nil
}
