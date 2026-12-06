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

// scaffoldFile is a file init keeps in the desk. Content is empty for
// .gitkeep placeholders, which only exist to keep an empty folder in Git.
type scaffoldFile struct {
	name    string
	content string
}

func scaffold() []scaffoldFile {
	return []scaffoldFile{
		{"README.md", readmeTemplate},
		{"skills/PRINCIPLES.md", principlesTemplate},
		{"backlog/epics/.gitkeep", ""},
		{"backlog/features/.gitkeep", ""},
		{"backlog/stories/.gitkeep", ""},
	}
}

// ensureScaffold creates the scaffold files that are missing from the desk
// worktree and commits them. It never overwrites a file that exists. It
// returns the files it committed, as slash-separated paths.
func ensureScaffold(path, ref string, message string) ([]string, error) {
	head, err := git(path, "symbolic-ref", "HEAD")
	if err != nil {
		return nil, err
	}
	if head != ref {
		return nil, fmt.Errorf("worktree at %s switched branches during setup", path)
	}
	var files []string
	for _, f := range scaffold() {
		full := filepath.Join(path, filepath.FromSlash(f.name))
		if filepath.Base(f.name) == ".gitkeep" {
			// A folder that holds items no longer needs its placeholder.
			if busy, err := hasOtherEntries(filepath.Dir(full)); err != nil || busy {
				if err != nil {
					return nil, err
				}
				continue
			}
		}
		if err := ensureDirectories(path, filepath.Dir(full)); err != nil {
			return nil, err
		}
		created, err := createFile(full, f.content)
		if err != nil {
			return nil, err
		}
		if created {
			files = append(files, f.name)
			continue
		}
		// Retry after a failed commit: pick up an untouched file that never
		// got committed, but leave anything the owner wrote alone.
		if existing, err := os.ReadFile(full); err == nil && string(existing) == f.content {
			files = append(files, f.name)
		}
	}
	if len(files) == 0 {
		return nil, nil
	}

	if _, err := git(path, append([]string{"add", "-f", "--"}, files...)...); err != nil {
		return nil, err
	}
	staged, err := git(path, append([]string{"diff", "--cached", "--name-only", "-z", "--"}, files...)...)
	if err != nil {
		return nil, err
	}
	var committed []string
	for _, name := range strings.Split(staged, "\x00") {
		if name != "" {
			committed = append(committed, name)
		}
	}
	if len(committed) == 0 {
		return nil, nil
	}
	// Restrict the commit to the scaffold, including when retrying after
	// a failed commit and someone has staged other planning files.
	if _, err := git(path, append([]string{"commit", "-m", message, "--"}, committed...)...); err != nil {
		return nil, err
	}
	return committed, nil
}

func hasOtherEntries(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if e.Name() != ".gitkeep" {
			return true, nil
		}
	}
	return false, nil
}

// ensureDirectories creates dir and any missing parents below root.
func ensureDirectories(root, dir string) error {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return err
	}
	current := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "." {
			continue
		}
		current = filepath.Join(current, part)
		if err := ensureDirectory(current); err != nil {
			return err
		}
	}
	return nil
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

// createFile writes content to a new file and reports whether it did. An
// existing regular file is left untouched.
func createFile(path, content string) (bool, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err == nil {
		_, writeErr := file.WriteString(content)
		return true, errors.Join(writeErr, file.Close())
	}
	if !errors.Is(err, os.ErrExist) {
		return false, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s must be a regular file", path)
	}
	return false, nil
}
