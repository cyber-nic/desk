---
name: desk
description: Use when setting up a personal planning worktree with git-desk or working with its Markdown backlog.
---

# git-desk

Git Desk keeps planning files in a linked worktree at `_desk/` within the host checkout. The worktree checks out a personal branch named `_desk_<name>`. For example, Git's configured user name `Nicolas Delorme` becomes `_desk_nicolas_delorme`.

## Set up or restore a desk

Run `git desk init` from the host checkout or one of its subdirectories. It reads `user.name` and `user.email` from Git configuration. Configure any missing settings before retrying. Creating a new planning branch requires Git 2.42 or newer.

Initialization reuses a matching local branch or fetches and tracks it from `origin`. A new branch starts with an independent history and a commit containing `backlog/epics/`, `backlog/features/`, and `backlog/stories/`. Rerun `git desk init` with the same Git identity to restore the worktree if its folder was deleted.

If initialization adds `_desk/` to the host `.gitignore`, review that edit in the host checkout. If another branch occupies `_desk/`, check which worktree and branch own the folder before changing them.

## Work with the backlog

Run `git desk go` to open a shell at the desk worktree root. Type `exit` to return to your original shell.

Keep epic, feature, and story files in the corresponding directories under `_desk/backlog/`. Use ordinary Git commands from the desk for planning changes. From the host repository root, use `git -C _desk status` to inspect the desk or `git -C _desk diff` to review unstaged changes. If asked to publish a new desk branch, run `git -C _desk push -u origin HEAD` from the host repository root.

Use `git desk help` or `git desk -h` for the command list. Use `git desk skill.md` to print this guide or `git desk skill` to write it to `.agents/skills/desk.md` in the current directory.

Run `git desk skill -g` to install the guide at `~/.agents/skills/desk/SKILL.md` for your user account.
