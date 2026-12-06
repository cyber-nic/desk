package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const defaultBranch = "_desk_sam_rivera"

func TestDesk(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "git-desk")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build git-desk: %v\n%s", err, out)
	}
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	t.Setenv("GIT_TEMPLATE_DIR", t.TempDir())

	t.Run("uses the configured identity without prompting", func(t *testing.T) {
		config := filepath.Join(t.TempDir(), ".gitconfig")
		writeFile(t, config, "[user]\n\tname = Nicolas Delorme\n\temail = me@ndelor.me\n")
		t.Setenv("GIT_CONFIG_GLOBAL", config)
		repo := t.TempDir()
		mustGit(t, repo, "init", "-b", "main")

		out := desk(t, repo, "Ignored Name\n", "init")
		if strings.Contains(out, "Name:") || strings.Contains(out, "Name [") {
			t.Fatalf("unexpected prompt: %q", out)
		}
		worktree := filepath.Join(repo, "_desk")
		requireEqual(t, mustGit(t, worktree, "branch", "--show-current"), "_desk_nicolas_delorme")
		requireEqual(t, mustGit(t, worktree, "log", "-1", "--format=%an <%ae>"), "Nicolas Delorme <me@ndelor.me>")
	})

	t.Run("requires a configured name and email before setup", func(t *testing.T) {
		for _, key := range []string{"user.name", "user.email"} {
			t.Run(key, func(t *testing.T) {
				repo := emptyRepo(t)
				mustGit(t, repo, "config", "--unset", key)
				out, err := runDesk(repo, "Ignored Name\n", "init")
				if err == nil {
					t.Fatalf("expected missing %s to fail, got %q", key, out)
				}
				requireContains(t, out, key)
				requireEqual(t, mustGit(t, repo, "status", "--porcelain"), "")
				requireEqual(t, mustGit(t, repo, "branch", "--list"), "")
			})
		}
	})

	t.Run("new, repeated, and restored setup from a subdirectory", func(t *testing.T) {
		repo := newRepo(t)
		writeFile(t, filepath.Join(repo, ".gitignore"), "/_desk/\n")
		mustGit(t, repo, "add", ".gitignore")
		mustGit(t, repo, "commit", "-m", "Ignore the desk")
		hostHead := mustGit(t, repo, "rev-parse", "HEAD")
		dir := filepath.Join(repo, "code directory")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}

		out := desk(t, dir, "", "init")
		requireContains(t, out, defaultBranch)
		requireContains(t, out, "_desk/")
		worktree := filepath.Join(repo, "_desk")
		firstCommit := mustGit(t, worktree, "rev-parse", "HEAD")
		requireEqual(t, mustGit(t, worktree, "rev-list", "--count", "HEAD"), "1")
		requireEqual(t, mustGit(t, worktree, "ls-tree", "-r", "--name-only", "HEAD"),
			"README.md\nbacklog/epics/.gitkeep\nbacklog/features/.gitkeep\nbacklog/stories/.gitkeep\nskills/PRINCIPLES.md")
		requireContains(t, mustGit(t, repo, "branch"), "+ "+defaultBranch)
		requireEqual(t, mustGit(t, repo, "status", "--porcelain"), "")
		requireEqual(t, readFile(t, filepath.Join(repo, ".gitignore")), "/_desk/\n")

		requireContains(t, desk(t, dir, "", "init"), "already set up")
		requireContains(t, desk(t, worktree, "", "init"), "already set up")
		requireEqual(t, mustGit(t, worktree, "rev-parse", "HEAD"), firstCommit)

		// Deleting the folder leaves a stale registration in Git.
		if err := os.RemoveAll(worktree); err != nil {
			t.Fatal(err)
		}
		desk(t, dir, "", "init")
		requireEqual(t, mustGit(t, worktree, "rev-parse", "HEAD"), firstCommit)
		requireEqual(t, mustGit(t, repo, "rev-parse", "HEAD"), hostHead)
		requireEqual(t, mustGit(t, repo, "status", "--porcelain"), "")
	})

	t.Run("adds missing scaffold files to an existing desk without overwriting", func(t *testing.T) {
		repo := newRepo(t)
		desk(t, repo, "", "init")
		worktree := filepath.Join(repo, "_desk")
		writeFile(t, filepath.Join(worktree, "README.md"), "my conventions\n")
		mustGit(t, worktree, "add", "README.md")
		mustGit(t, worktree, "commit", "-m", "Own the README")
		mustGit(t, worktree, "rm", "-q", "skills/PRINCIPLES.md")
		mustGit(t, worktree, "commit", "-m", "Drop principles")
		before := mustGit(t, worktree, "rev-list", "--count", "HEAD")
		after := map[string]string{"3": "4"}[before]

		out := desk(t, repo, "", "init")
		requireContains(t, out, "already set up")
		requireContains(t, out, "Added _desk/skills/PRINCIPLES.md")
		if strings.Contains(out, "README.md") {
			t.Fatalf("README.md was reported but already existed: %q", out)
		}
		requireEqual(t, readFile(t, filepath.Join(worktree, "README.md")), "my conventions\n")
		requireEqual(t, mustGit(t, worktree, "rev-list", "--count", "HEAD"), after)
		requireEqual(t, mustGit(t, worktree, "status", "--porcelain"), "")

		out = desk(t, repo, "", "init")
		if strings.Contains(out, "Added") {
			t.Fatalf("second run added files: %q", out)
		}
		requireEqual(t, mustGit(t, worktree, "rev-list", "--count", "HEAD"), after)
	})

	t.Run("updates the host ignore file without staging it", func(t *testing.T) {
		repo := newRepo(t)
		writeFile(t, filepath.Join(repo, ".gitignore"), "# keep this comment")
		mustGit(t, repo, "add", ".gitignore")
		mustGit(t, repo, "commit", "-m", "Add host ignore file")
		hostHead := mustGit(t, repo, "rev-parse", "HEAD")

		mustGit(t, repo, "config", "user.name", "  Zoë / 李 .. Test  ")
		out := desk(t, repo, "", "init")
		requireContains(t, out, "_desk_zoë_李_test")
		requireContains(t, out, ".gitignore")
		requireEqual(t, readFile(t, filepath.Join(repo, ".gitignore")), "# keep this comment\n_desk/\n")
		requireEqual(t, mustGit(t, repo, "status", "--porcelain"), " M .gitignore")
		requireEqual(t, mustGit(t, repo, "rev-parse", "HEAD"), hostHead)
		mustGit(t, repo, "config", "user.name", "Zoë 李 Test")
		desk(t, repo, "", "init")
		requireEqual(t, readFile(t, filepath.Join(repo, ".gitignore")), "# keep this comment\n_desk/\n")
	})

	t.Run("creates an ignore file in an unborn repository", func(t *testing.T) {
		repo := emptyRepo(t)
		desk(t, repo, "", "init")
		requireEqual(t, readFile(t, filepath.Join(repo, ".gitignore")), "_desk/\n")
		requireEqual(t, mustGit(t, repo, "status", "--porcelain"), "?? .gitignore")
		requireEqual(t, mustGit(t, repo, "branch", "--show-current"), "main")
		requireEqual(t, mustGit(t, filepath.Join(repo, "_desk"), "rev-list", "--count", "HEAD"), "1")
	})

	t.Run("uses an existing wildcard ignore rule", func(t *testing.T) {
		repo := newRepo(t)
		path := filepath.Join(repo, ".gitignore")
		writeFile(t, path, "*desk*/\n")
		desk(t, repo, "", "init")
		requireEqual(t, readFile(t, path), "*desk*/\n")
	})

	t.Run("ignores the desk when an earlier rule is negated", func(t *testing.T) {
		repo := newRepo(t)
		path := filepath.Join(repo, ".gitignore")
		writeFile(t, path, "_desk/\n!_desk/\n")
		desk(t, repo, "", "init")
		requireEqual(t, readFile(t, path), "_desk/\n!_desk/\n/_desk/\n")
		requireEqual(t, mustGit(t, repo, "check-ignore", "_desk/"), "_desk/")
	})

	t.Run("preserves a trailing newline in the repository path", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Windows does not support newlines in path components")
		}
		parent := t.TempDir()
		other := filepath.Join(parent, "host")
		repo := other + "\n"
		for _, dir := range []string{other, repo} {
			mustGit(t, parent, "init", "-b", "main", dir)
			mustGit(t, dir, "config", "user.email", "sam@example.invalid")
			mustGit(t, dir, "config", "user.name", "Sam Rivera")
		}
		desk(t, repo, "", "init")
		requireEqual(t, mustGit(t, filepath.Join(repo, "_desk"), "branch", "--show-current"), defaultBranch)
		requireEqual(t, mustGit(t, other, "branch", "--list", defaultBranch), "")
	})

	t.Run("fetches and tracks a remote-only branch in a single-branch clone", func(t *testing.T) {
		seed := newRepo(t)
		bare := filepath.Join(t.TempDir(), "remote.git")
		mustGit(t, filepath.Dir(bare), "init", "--bare", "-b", "main", bare)
		mustGit(t, seed, "remote", "add", "origin", bare)
		mustGit(t, seed, "push", "origin", "main")
		repo := filepath.Join(t.TempDir(), "clone")
		mustGit(t, filepath.Dir(repo), "clone", "--single-branch", bare, repo)

		desk(t, seed, "", "init")
		seedDesk := filepath.Join(seed, "_desk")
		writeFile(t, filepath.Join(seedDesk, "backlog", "stories", "example.md"), "# Existing story\n")
		mustGit(t, seedDesk, "add", "backlog/stories/example.md")
		mustGit(t, seedDesk, "commit", "-m", "Add a story")
		mustGit(t, seedDesk, "push", "origin", defaultBranch)
		remoteHead := mustGit(t, seedDesk, "rev-parse", "HEAD")

		requireEqual(t, mustGit(t, repo, "branch", "--list", defaultBranch), "")
		requireEqual(t, mustGit(t, repo, "branch", "--remotes", "--list", "origin/"+defaultBranch), "")
		// A leftover ref can exist without a fetch mapping. A similarly
		// named local branch must not mask the remote-tracking ref either.
		mustGit(t, repo, "update-ref", "refs/remotes/origin/"+defaultBranch, "HEAD")
		mustGit(t, repo, "branch", "origin/"+defaultBranch)
		configureIdentity(t, repo)
		desk(t, repo, "", "init")
		worktree := filepath.Join(repo, "_desk")
		requireEqual(t, mustGit(t, worktree, "rev-parse", "--symbolic-full-name", "@{upstream}"), "refs/remotes/origin/"+defaultBranch)
		requireEqual(t, mustGit(t, worktree, "rev-parse", "HEAD"), remoteHead)
		requireEqual(t, readFile(t, filepath.Join(worktree, "backlog", "stories", "example.md")), "# Existing story\n")

		// A custom refmap must not make init overwrite unrelated branches.
		second := filepath.Join(t.TempDir(), "clone")
		mustGit(t, filepath.Dir(second), "clone", "--single-branch", bare, second)
		mustGit(t, second, "branch", "elsewhere")
		original := mustGit(t, second, "rev-parse", "refs/heads/elsewhere")
		mustGit(t, second, "config", "--add", "remote.origin.fetch", "+refs/heads/"+defaultBranch+":refs/heads/elsewhere")
		configureIdentity(t, second)
		desk(t, second, "", "init")
		requireEqual(t, mustGit(t, second, "rev-parse", "refs/heads/elsewhere"), original)
	})

	t.Run("preserves an unrelated moved worktree when restoring the desk", func(t *testing.T) {
		repo := newRepo(t)
		desk(t, repo, "", "init")
		other := filepath.Join(t.TempDir(), "feature")
		mustGit(t, repo, "worktree", "add", "-b", "feature", other)
		writeFile(t, filepath.Join(other, "draft.md"), "# Keep staged\n")
		mustGit(t, other, "add", "draft.md")
		moved := filepath.Join(filepath.Dir(other), "moved")
		if err := os.Rename(other, moved); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(filepath.Join(repo, "_desk")); err != nil {
			t.Fatal(err)
		}
		desk(t, repo, "", "init")
		mustGit(t, repo, "worktree", "repair", moved)
		requireEqual(t, mustGit(t, moved, "diff", "--cached", "--name-only"), "draft.md")
	})

	t.Run("reports a missing locked desk without replacing it", func(t *testing.T) {
		repo := newRepo(t)
		desk(t, repo, "", "init")
		mustGit(t, repo, "worktree", "lock", "_desk")
		if err := os.Rename(filepath.Join(repo, "_desk"), filepath.Join(repo, "moved")); err != nil {
			t.Fatal(err)
		}
		out, err := runDesk(repo, "", "init")
		if err == nil {
			t.Fatalf("expected missing locked worktree to fail, got %q", out)
		}
		requireContains(t, out, "locked")
		requireContains(t, mustGit(t, repo, "worktree", "list", "--porcelain"), "locked")
	})

	t.Run("simultaneous runs share one desk", func(t *testing.T) {
		repo := newRepo(t)
		type result struct {
			out string
			err error
		}
		results := make(chan result, 6)
		for i := 0; i < cap(results); i++ {
			go func() {
				out, err := runDesk(repo, "", "init")
				results <- result{out, err}
			}()
		}
		for i := 0; i < cap(results); i++ {
			res := <-results
			if res.err != nil {
				t.Errorf("concurrent init: %v\n%s", res.err, res.out)
			}
		}
		requireEqual(t, readFile(t, filepath.Join(repo, ".gitignore")), "_desk/\n")
		worktrees := mustGit(t, repo, "worktree", "list", "--porcelain")
		if count := strings.Count(worktrees, "branch refs/heads/"+defaultBranch); count != 1 {
			t.Fatalf("expected one desk registration, got %d\n%s", count, worktrees)
		}
	})

	t.Run("retries a failed root commit without including other staged files", func(t *testing.T) {
		repo := newRepo(t)
		mustGit(t, repo, "config", "commit.gpgsign", "true")
		mustGit(t, repo, "config", "gpg.program", filepath.Join(t.TempDir(), "missing-gpg"))
		out, err := runDesk(repo, "", "init")
		if err == nil {
			t.Fatalf("expected the commit to fail signing, got %q", out)
		}
		requireContains(t, out, "missing-gpg")

		worktree := filepath.Join(repo, "_desk")
		writeFile(t, filepath.Join(worktree, "draft.md"), "# Draft\n")
		mustGit(t, worktree, "add", "draft.md")
		mustGit(t, repo, "config", "commit.gpgsign", "false")
		desk(t, repo, "", "init")
		requireEqual(t, mustGit(t, worktree, "ls-tree", "-r", "--name-only", "HEAD"),
			"README.md\nbacklog/epics/.gitkeep\nbacklog/features/.gitkeep\nbacklog/stories/.gitkeep\nskills/PRINCIPLES.md")
		requireEqual(t, mustGit(t, worktree, "diff", "--cached", "--name-only"), "draft.md")
	})

	t.Run("leaves a conflicting worktree alone", func(t *testing.T) {
		repo := newRepo(t)
		desk(t, repo, "", "init")
		mustGit(t, repo, "config", "user.name", "Different Name")
		out, err := runDesk(repo, "", "init")
		if err == nil {
			t.Fatalf("expected conflicting worktree to fail, got %q", out)
		}
		requireContains(t, out, defaultBranch)
		requireEqual(t, mustGit(t, filepath.Join(repo, "_desk"), "branch", "--show-current"), defaultBranch)
		requireEqual(t, mustGit(t, repo, "branch", "--list", "_desk_different_name"), "")
	})

	t.Run("rejects unusable names and directories outside Git", func(t *testing.T) {
		repo := emptyRepo(t)
		for _, input := range []string{"", "..."} {
			mustGit(t, repo, "config", "user.name", input)
			out, err := runDesk(repo, "", "init")
			if err == nil {
				t.Fatalf("expected invalid name %q to fail", input)
			}
			requireContains(t, out, "name")
		}
		out, err := runDesk(t.TempDir(), "", "init")
		if err == nil {
			t.Fatal("expected init outside Git to fail")
		}
		requireContains(t, out, "Git repository")
	})

	t.Run("shows help using Git's external command entry point", func(t *testing.T) {
		dir := t.TempDir()
		requireContains(t, desk(t, dir, "", "-h"), "git desk init")
		requireContains(t, desk(t, dir, "", "help"), "git desk init")
		requireContains(t, desk(t, dir, "", "help"), "git desk go")
	})

	t.Run("opens a shell at the desk from any worktree subdirectory", func(t *testing.T) {
		repo := newRepo(t)
		desk(t, repo, "", "init")
		path := filepath.Join(repo, "_desk")
		want := mustGit(t, path, "rev-parse", "--show-toplevel")
		input := "git rev-parse --show-toplevel\nexit\n"
		if runtime.GOOS == "windows" {
			t.Setenv("COMSPEC", "cmd.exe")
			input = strings.ReplaceAll(input, "\n", "\r\n")
		} else {
			t.Setenv("SHELL", "/bin/sh")
		}
		subdir := filepath.Join(repo, "code directory")
		if err := os.Mkdir(subdir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, dir := range []string{repo, subdir, filepath.Join(path, "backlog")} {
			requireContains(t, desk(t, dir, input, "go"), want)
		}
	})

	t.Run("go requires an existing desk worktree", func(t *testing.T) {
		repo := newRepo(t)
		if err := os.Mkdir(filepath.Join(repo, "_desk"), 0o755); err != nil {
			t.Fatal(err)
		}
		out, err := runDesk(repo, "", "go")
		if err == nil {
			t.Fatalf("expected go to fail without a worktree, got %q", out)
		}
		requireContains(t, out, "git desk init")
	})

	t.Run("prints the embedded skill from outside the source checkout", func(t *testing.T) {
		want := readFile(t, "SKILL.md")
		dir := t.TempDir()
		cmd := exec.Command(bin, "skill.md")
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git-desk skill.md: %v", err)
		}
		requireEqual(t, string(out), want)
		requireEqual(t, desk(t, dir, "", "skill.md"), want)
		if _, err := os.Stat(filepath.Join(dir, ".agents")); !os.IsNotExist(err) {
			t.Fatalf("printing the skill should not create .agents, got %v", err)
		}
		help := desk(t, dir, "", "help")
		requireContains(t, help, "git desk skill ")
		requireContains(t, help, "git desk skill.md")
	})

	t.Run("writes and updates the embedded skill in the current directory", func(t *testing.T) {
		want := readFile(t, "SKILL.md")
		dir := t.TempDir()
		path := filepath.Join(".agents", "skills", "desk.md")
		cmd := exec.Command(bin, "skill")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git-desk skill: %v\n%s", err, out)
		}
		requireContains(t, string(out), path)
		requireEqual(t, readFile(t, filepath.Join(dir, path)), want)
		writeFile(t, filepath.Join(dir, path), "An older copy\n")
		desk(t, dir, "", "skill")
		requireEqual(t, readFile(t, filepath.Join(dir, path)), want)
	})

	t.Run("installs the embedded skill in the user home directory", func(t *testing.T) {
		home, dir := t.TempDir(), t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		path := filepath.Join(home, ".agents", "skills", "desk", "SKILL.md")
		cmd := exec.Command(bin, "skill", "-g")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git-desk skill -g: %v\n%s", err, out)
		}
		requireContains(t, string(out), path)
		want := readFile(t, "SKILL.md")
		requireEqual(t, readFile(t, path), want)
		requireContains(t, desk(t, dir, "", "skill", "-g"), path)
		if _, err := os.Stat(filepath.Join(dir, ".agents")); !os.IsNotExist(err) {
			t.Fatalf("global install should leave the current directory alone, got %v", err)
		}
	})
}

func configureIdentity(t *testing.T, repo string) {
	t.Helper()
	mustGit(t, repo, "config", "user.name", "Sam Rivera")
	mustGit(t, repo, "config", "user.email", "sam@example.invalid")
}

func emptyRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	mustGit(t, repo, "init", "-b", "main")
	configureIdentity(t, repo)
	return repo
}

func newRepo(t *testing.T) string {
	t.Helper()
	repo := emptyRepo(t)
	mustGit(t, repo, "commit", "--allow-empty", "-m", "Initial host commit")
	return repo
}

func mustGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimRight(string(out), "\r\n")
}

func runDesk(dir, input string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"desk"}, args...)...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func desk(t *testing.T, dir, input string, args ...string) string {
	t.Helper()
	out, err := runDesk(dir, input, args...)
	if err != nil {
		t.Fatalf("git desk %v: %v\n%s", args, err, out)
	}
	return out
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func requireEqual(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func requireContains(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Fatalf("expected %q in %q", want, got)
	}
}
