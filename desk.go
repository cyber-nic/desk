package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

const deskFolder = "_desk"

func initDesk(out io.Writer) error {
	root, err := repositoryRoot()
	if err != nil {
		return err
	}

	branch, err := configuredBranch(root)
	if err != nil {
		return err
	}
	lock, err := lockDesk(root)
	if err != nil {
		return err
	}
	defer lock.Close()

	worktrees, err := listWorktrees(root)
	if err != nil {
		// Older Git versions may lack the NUL-delimited worktree listing too.
		if exitCodeIs(err, 129) {
			if versionErr := requireOrphanSupport(root); versionErr != nil {
				return versionErr
			}
		}
		return err
	}
	root = deskHostRoot(root, worktrees)
	path := filepath.Join(root, deskFolder)
	current := findWorktree(worktrees, path)
	ref := "refs/heads/" + branch

	if current != nil && !current.prunable {
		if _, err := os.Stat(filepath.Join(path, ".git")); err != nil {
			if current.locked && errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("the locked worktree at %s is missing, restore it or unlock it and retry", path)
			}
			return fmt.Errorf("check the worktree at %s: %w", path, err)
		}
		if current.branch != ref {
			if current.branch == "" {
				return fmt.Errorf("%s is a worktree with a detached HEAD, expected branch %s", path, branch)
			}
			return fmt.Errorf("%s is already checked out on %s, expected %s", path, strings.TrimPrefix(current.branch, "refs/heads/"), branch)
		}
	}
	tracked, err := git(root, "ls-files", "-z", "--", deskFolder)
	if err != nil {
		return err
	}
	if tracked != "" {
		return fmt.Errorf("%s contains files tracked by the host repository", path)
	}

	if current != nil && current.prunable {
		if err := pruneDesk(root, current.path, worktrees); err != nil {
			return err
		}
		current = nil
	}
	if current == nil {
		if err := addWorktree(root, path, branch); err != nil {
			return err
		}
	}
	ignoreChanged, err := ensureIgnored(root)
	if err != nil {
		return err
	}
	committed, err := hasRef(root, ref)
	if err != nil {
		return err
	}
	message := "Complete desk scaffold"
	if !committed {
		message = "Initialize planning backlog"
	}
	added, err := ensureScaffold(path, ref, message)
	if err != nil {
		return err
	}
	if current != nil && committed {
		fmt.Fprintf(out, "Desk already set up on %s in %s/\n", branch, deskFolder)
	} else {
		fmt.Fprintf(out, "Desk ready on %s in %s/\n", branch, deskFolder)
		fmt.Fprintf(out, "Open %s to start planning in backlog/.\n", path)
	}
	for _, name := range added {
		fmt.Fprintf(out, "Added %s/%s\n", deskFolder, name)
	}
	if ignoreChanged {
		fmt.Fprintf(out, "Review the %s/ rule added to the host .gitignore.\n", deskFolder)
	}
	return nil
}

func repositoryRoot() (string, error) {
	root, err := git("", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("run from a Git repository with a working tree: %w", err)
	}
	return root, nil
}

func deskHostRoot(root string, worktrees []worktree) string {
	// Inside the desk, use its parent if it belongs to the same repository.
	if filepath.Base(root) == deskFolder {
		parent := filepath.Dir(root)
		if host := findWorktree(worktrees, parent); host != nil && !host.prunable {
			return parent
		}
	}
	return root
}

func configuredBranch(root string) (string, error) {
	name, err := requiredUserConfig(root, "user.name")
	if err != nil {
		return "", err
	}
	if _, err := requiredUserConfig(root, "user.email"); err != nil {
		return "", err
	}
	var slug strings.Builder
	separator := false
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			separator = slug.Len() > 0
			continue
		}
		if separator {
			slug.WriteByte('_')
			separator = false
		}
		slug.WriteRune(unicode.ToLower(r))
	}
	if slug.Len() == 0 {
		return "", fmt.Errorf("Git user.name must contain at least one letter or number")
	}
	return deskFolder + "_" + slug.String(), nil
}

func requiredUserConfig(root, key string) (string, error) {
	value, err := git(root, "config", "--get", key)
	if err != nil && !exitCodeIs(err, 1) {
		return "", err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("Git %s is required. Set it in .gitconfig with git config --global %s <value>", key, key)
	}
	return value, nil
}

type worktree struct {
	path     string
	branch   string
	prunable bool
	locked   bool
}

func listWorktrees(root string) ([]worktree, error) {
	result, err := git(root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	var worktrees []worktree
	for _, record := range strings.Split(result, "\x00\x00") {
		var tree worktree
		for _, field := range strings.Split(record, "\x00") {
			key, value, _ := strings.Cut(field, " ")
			switch key {
			case "worktree":
				tree.path = filepath.Clean(value)
			case "branch":
				tree.branch = value
			case "prunable":
				tree.prunable = true
			case "locked":
				tree.locked = true
			}
		}
		if tree.path != "" {
			worktrees = append(worktrees, tree)
		}
	}
	return worktrees, nil
}

func findWorktree(worktrees []worktree, path string) *worktree {
	path = filepath.Clean(path)
	for _, tree := range worktrees {
		if tree.path == path || (runtime.GOOS == "windows" && strings.EqualFold(tree.path, path)) {
			return &tree
		}
	}
	return nil
}

func pruneDesk(root, path string, worktrees []worktree) error {
	args := []string{"worktree", "prune", "--expire=now"}
	for _, tree := range worktrees {
		// An unrelated worktree might have been moved with staged changes.
		if tree.prunable && tree.path != path {
			args = []string{"worktree", "remove", "--", path}
			break
		}
	}
	_, err := git(root, args...)
	return err
}

func addWorktree(root, path, branch string) error {
	info, err := os.Lstat(path)
	if err == nil && !info.IsDir() {
		return fmt.Errorf("%s exists and is not a directory", path)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	ref := "refs/heads/" + branch
	local, err := hasRef(root, ref)
	if err != nil {
		return err
	}
	args := []string{"worktree", "add", "--", path, branch}
	if !local {
		remote, err := originHasRef(root, ref)
		if err != nil {
			return err
		}
		if remote {
			if err := fetchPlanningBranch(root, branch); err != nil {
				return err
			}
			args = []string{"worktree", "add", "--track", "-b", branch, "--", path, "refs/remotes/origin/" + branch}
		} else {
			if err := requireOrphanSupport(root); err != nil {
				return err
			}
			args = []string{"worktree", "add", "--orphan", "-b", branch, "--", path}
		}
	}

	_, err = git(root, args...)
	return err
}

func originHasRef(root, ref string) (bool, error) {
	remotes, err := git(root, "remote")
	if err != nil {
		return false, err
	}
	for _, remote := range strings.Split(remotes, "\n") {
		if strings.TrimSuffix(remote, "\r") != "origin" {
			continue
		}
		result, err := git(root, "ls-remote", "--exit-code", "--refs", "origin", ref)
		if exitCodeIs(err, 2) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		for _, line := range strings.Split(result, "\n") {
			_, name, _ := strings.Cut(line, "\t")
			if strings.TrimSuffix(name, "\r") == ref {
				return true, nil
			}
		}
	}
	return false, nil
}

func fetchPlanningBranch(root, branch string) error {
	ref := "refs/heads/" + branch
	tracking := "refs/remotes/origin/" + branch
	if _, err := git(root, "fetch", "--no-tags", "--no-prune", "--no-recurse-submodules", "--refmap=", "origin", "+"+ref+":"+tracking); err != nil {
		return err
	}
	mappings, err := git(root, "config", "--get-all", "remote.origin.fetch")
	if err != nil && !exitCodeIs(err, 1) {
		return err
	}
	for _, mapping := range strings.Split(mappings, "\n") {
		src, dest, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(mapping), "+"), ":")
		if src == ref && dest == tracking {
			return nil
		}
		prefix, suffix, wildcard := strings.Cut(src, "*")
		if wildcard && len(ref) >= len(prefix)+len(suffix) && strings.HasPrefix(ref, prefix) && strings.HasSuffix(ref, suffix) {
			matched := ref[len(prefix) : len(ref)-len(suffix)]
			if strings.Replace(dest, "*", matched, 1) == tracking {
				return nil
			}
		}
	}

	// A single-branch clone needs a mapping for future fetches and pulls.
	_, err = git(root, "remote", "set-branches", "--add", "origin", branch)
	return err
}
