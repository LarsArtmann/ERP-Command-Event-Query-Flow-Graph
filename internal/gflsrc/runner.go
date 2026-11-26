package gflsrc

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Runner struct {
	Bin string
}

type Validated struct {
	Output string
}

func FindRunner(override string) (Runner, error) {
	if override != "" {
		if _, err := os.Stat(override); err != nil {
			return Runner{}, fmt.Errorf("gfl binary %s: %w", override, err)
		}

		return Runner{Bin: override}, nil
	}

	if fromEnv := os.Getenv("GFL_BIN"); fromEnv != "" {
		return Runner{Bin: fromEnv}, nil
	}

	path, err := exec.LookPath("gfl")
	if err != nil {
		return Runner{}, errors.New("gfl binary not found: build it from the sibling checkout with `cd ../graph-features-language && go build -o /tmp/gfl ./cmd/gfl` and set GFL_BIN, or pass --gfl")
	}

	return Runner{Bin: path}, nil
}

func (r Runner) Validate(ctx context.Context, merged, eventsFile string) (Validated, error) {
	args := []string{"validate", merged}
	if eventsFile != "" {
		args = append(args, "--events-file", eventsFile)
	}

	output, err := r.run(ctx, args...)

	return Validated{Output: string(output)}, err
}

func (r Runner) ExportJSON(ctx context.Context, merged string) (Document, error) {
	output, err := r.run(ctx, "export", "json", merged)
	if err != nil {
		return Document{}, err
	}

	var document Document

	if err := json.Unmarshal(output, &document); err != nil {
		return Document{}, fmt.Errorf("decode gfl export json: %w", err)
	}

	return document, nil
}

func (r Runner) run(ctx context.Context, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, r.Bin, args...)

	var stdout, stderr bytes.Buffer

	command.Stdout = &stdout
	command.Stderr = &stderr

	if err := command.Run(); err != nil {
		details := strings.TrimSpace(stderr.String() + stdout.String())

		return nil, fmt.Errorf("gfl %s failed: %w\n%s", strings.Join(args, " "), err, details)
	}

	return stdout.Bytes(), nil
}
