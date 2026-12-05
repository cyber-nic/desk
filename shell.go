package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
)

func openDeskShell(out io.Writer) error {
	root, err := repositoryRoot()
	if err != nil {
		return err
	}
	worktrees, err := listWorktrees(root)
	if err != nil {
		return err
	}
	path := filepath.Join(deskHostRoot(root, worktrees), deskFolder)
	if desk := findWorktree(worktrees, path); desk == nil || desk.prunable {
		return fmt.Errorf("no desk worktree at %s. Run git desk init first", path)
	}
	if _, err := os.Stat(filepath.Join(path, ".git")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("desk worktree at %s is missing. Run git desk init to restore it", path)
		}
		return err
	}

	cmd := exec.Command(userShell())
	cmd.Dir = path
	cmd.Env = worktreeEnvironment(cmd.Environ())
	cmd.Stdin = os.Stdin
	cmd.Stdout = out
	cmd.Stderr = os.Stderr

	// The shell shares the terminal and handles its own keyboard interrupts.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("shell in %s: %w", path, err)
	}
	return nil
}

func userShell() string {
	if runtime.GOOS == "windows" {
		if shell := os.Getenv("COMSPEC"); shell != "" {
			return shell
		}
		return "cmd.exe"
	}
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	return "/bin/sh"
}
