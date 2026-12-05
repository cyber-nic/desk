package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func lockDesk(root string) (*os.File, error) {
	gitDir, err := git(root, "rev-parse", "--git-common-dir")
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(root, gitDir)
	}
	// Worktrees share this directory, so the lock covers every checkout.
	file, err := os.OpenFile(filepath.Join(gitDir, "git-desk.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open desk setup lock: %w", err)
	}
	if err := lockFile(file); err != nil {
		file.Close()
		return nil, fmt.Errorf("lock desk setup: %w", err)
	}
	return file, nil
}
