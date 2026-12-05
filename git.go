package main

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = worktreeEnvironment(cmd.Environ())
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err == nil {
		result := strings.TrimSuffix(string(out), "\n")
		if runtime.GOOS == "windows" {
			result = strings.TrimSuffix(result, "\r")
		}
		return result, nil
	}
	if detail := strings.TrimSpace(stderr.String()); detail != "" {
		return "", fmt.Errorf("git %s: %s (%w)", args[0], detail, err)
	}
	return "", fmt.Errorf("git %s: %w", args[0], err)
}

func worktreeEnvironment(env []string) []string {
	filtered := env[:0]
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		// Let Git discover the repository and index from the working directory.
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE",
			"GIT_PREFIX", "GIT_IMPLICIT_WORK_TREE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_GRAFT_FILE", "GIT_SHALLOW_FILE":
			continue
		}
		filtered = append(filtered, entry)
	}
	return filtered
}

func exitCodeIs(err error, code int) bool {
	var exitErr *exec.ExitError
	return errors.As(err, &exitErr) && exitErr.ExitCode() == code
}

func hasRef(dir, ref string) (bool, error) {
	_, err := git(dir, "show-ref", "--verify", "--quiet", ref)
	if exitCodeIs(err, 1) {
		return false, nil
	}
	return err == nil, err
}

func requireOrphanSupport(root string) error {
	version, err := git(root, "--version")
	if err != nil {
		return err
	}
	var major, minor int
	if _, err := fmt.Sscanf(version, "git version %d.%d", &major, &minor); err != nil {
		return fmt.Errorf("could not parse Git version %q", version)
	}
	if major < 2 || (major == 2 && minor < 42) {
		return fmt.Errorf("creating a planning branch requires Git 2.42 or newer (found %s)", version)
	}
	return nil
}
