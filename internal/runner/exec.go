package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func SplitCommand(cmdStr string) ([]string, error) {
	cmdStr = strings.TrimSpace(cmdStr)
	if cmdStr == "" {
		return nil, fmt.Errorf("empty command")
	}

	var parts []string
	var current strings.Builder
	inQuote := false
	var quoteChar rune

	for _, r := range cmdStr {
		switch {
		case r == '\'' || r == '"':
			if inQuote && r == quoteChar {
				inQuote = false // closing quote
			} else if !inQuote {
				inQuote = true // opening quote
				quoteChar = r
			} else {
				current.WriteRune(r)
			}
		case r == ' ' || r == '\t':
			if inQuote {
				current.WriteRune(r)
			} else if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}

	if inQuote {
		return nil, fmt.Errorf("unclosed quote in command: %s", cmdStr)
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	return parts, nil
}

func ExecuteCommand(ctx context.Context, workDir string, cmdStr string, opts RunnerOptions) (*ExecutionResult, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()
	parsed, err := SplitCommand(cmdStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse command: %w", err)
	}
	cmd := exec.CommandContext(ctx, parsed[0], parsed[1:]...)
	SetSysProcAttr(cmd)

	cmd.Dir = workDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	startTime := time.Now()
	err = cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	duration := time.Since(startTime)

	if ctx.Err() == context.DeadlineExceeded {
		return &ExecutionResult{
			Command:  cmdStr,
			Success:  false,
			ExitCode: -1,
			Stdout:   stdout.String(),
			Stderr:   stderr.String(),
			Duration: duration,
			Error:    "command timed out",
		}, fmt.Errorf("command timed out")
	}

	errStr := ""

	if err != nil {
		errStr = err.Error()
	}

	success := err == nil && exitCode == 0
	// In pytest, exit code 5 means no tests were collected (not a test failure)
	if strings.Contains(cmdStr, "pytest") && exitCode == 5 &&
		(strings.Contains(stdout.String(), "collected 0 items") || strings.Contains(stdout.String(), "no tests ran")) {
		success = true
		errStr = ""
	}

	return &ExecutionResult{
		Command:  cmdStr,
		ExitCode: exitCode,
		Success:  success,
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Duration: duration,
		Error:    errStr,
	}, nil
}
