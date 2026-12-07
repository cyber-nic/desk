# git-desk

Keep your planning backlog in a Git worktree at `_desk/` inside your repository. Its markdown files live on a personal branch named `_desk_<name>` with its own history.

## Install

Build from this checkout with Go 1.22 or newer, then put the executable on your `PATH`.

`make build` writes `build/git-desk`. `make install` builds it and installs it where `go install` would (`$GOBIN`, or `$GOPATH/bin` if unset). Override the install directory with `make install BINDIR="$HOME/.local/bin"`.

You can also build directly with Go.

```sh
go build -o git-desk .
```

Use `go build -o git-desk.exe .` on Windows. Git must also be on your `PATH`. Creating a new planning branch requires Git 2.42 or newer.

## Set up your desk

Run this command from any subdirectory of your Git checkout.

```sh
git desk init
```

`init` requires Git's `user.name` and `user.email` settings. Git reads these from your Git configuration, including the `[user]` section in `~/.gitconfig`. To set them globally, use `git config --global user.name "Your Name"` and `git config --global user.email "you@example.com"`.

The branch name comes from `user.name`. For example, Sam Rivera gets `_desk_sam_rivera`. A new desk starts with `backlog/epics/`, `backlog/features/`, and `backlog/stories/`.

If the branch already exists locally or on `origin`, `init` checks it out with its history. Run `init` again with the same Git user name to restore the worktree after deleting its folder.

Run `git desk go` to open a shell in `_desk/`. Type `exit` to return to your original shell.

When needed, `init` adds `_desk/` to the host `.gitignore` and leaves the edit for you to review and commit. Create and commit your planning files from inside `_desk/`. To publish a new planning branch to `origin`, run `git push -u origin HEAD` from that folder.

Run `git desk -h` or `git desk help` for command-line help.
Run `git desk skill.md` to print the embedded [Markdown usage guide](SKILL.md), or `git desk skill` to write it to `.agents/skills/desk.md` in the current directory.
Run `git desk skill -g` to install it at `~/.agents/skills/desk/SKILL.md`.

## Test

Run `go test ./...` with Git 2.42 or newer.
