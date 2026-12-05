package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func writeSkill(global bool) (string, error) {
	path := filepath.Join(".agents", "skills", "desk.md")
	if global {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find home directory: %w", err)
		}
		path = filepath.Join(home, ".agents", "skills", "desk", "SKILL.md")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(skillMarkdown), 0o644)
}

func ensureIgnored(root string) (bool, error) {
	path := filepath.Join(root, ".gitignore")
	info, err := os.Lstat(path)
	missing := errors.Is(err, os.ErrNotExist)
	if err != nil && !missing {
		return false, err
	}
	if !missing && !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s must be a regular file", path)
	}
	rule := deskFolder + "/"
	var content []byte
	if !missing {
		match, err := git(root, "check-ignore", "-v", "--no-index", "--", rule)
		if err != nil && !exitCodeIs(err, 1) {
			return false, err
		}
		if strings.HasPrefix(match, ".gitignore:") {
			return false, nil
		}
		content, err = os.ReadFile(path)
		if err != nil {
			return false, err
		}
	}
	var plain, anchored bool
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimRight(strings.TrimSuffix(line, "\r"), " ")
		plain = plain || line == rule
		anchored = anchored || line == "/"+rule
	}
	if plain && anchored {
		return false, fmt.Errorf("move a %s rule below the conflicting rule in the host .gitignore and retry", rule)
	}
	if plain {
		rule = "/" + rule
	}

	newline := "\n"
	if strings.Contains(string(content), "\r\n") {
		newline = "\r\n"
	}
	addition := rule + newline
	if len(content) > 0 && content[len(content)-1] != '\n' {
		addition = newline + addition
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return false, err
	}
	_, writeErr := file.WriteString(addition)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return false, fmt.Errorf("update %s: %w", path, err)
	}
	return true, nil
}

func commitBacklog(path, ref string) error {
	head, err := git(path, "symbolic-ref", "HEAD")
	if err != nil {
		return err
	}
	if head != ref {
		return fmt.Errorf("worktree at %s switched branches during setup", path)
	}
	if err := ensureDirectory(filepath.Join(path, "backlog")); err != nil {
		return err
	}
	var files []string
	for _, kind := range []string{"epics", "features", "stories"} {
		dir := filepath.Join("backlog", kind)
		if err := ensureDirectory(filepath.Join(path, dir)); err != nil {
			return err
		}
		name := filepath.Join(dir, ".gitkeep")
		if err := createPlaceholder(filepath.Join(path, name)); err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(name))
	}

	if _, err := git(path, append([]string{"add", "-f", "--"}, files...)...); err != nil {
		return err
	}
	// Restrict the commit to the layout, including when retrying after
	// a failed commit and someone has staged other planning files.
	_, err = git(path, append([]string{"commit", "-m", "Initialize planning backlog", "--"}, files...)...)
	return err
}

func ensureDirectory(path string) error {
	if err := os.Mkdir(path, 0o755); !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s exists and is not a directory", path)
	}
	return nil
}

func createPlaceholder(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err == nil {
		return file.Close()
	}
	if !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s must be a regular file", path)
	}
	return nil
}
