package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"
)

//go:embed SKILL.md
var skillMarkdown string

//go:embed templates/README.md
var readmeTemplate string

//go:embed templates/PRINCIPLES.md
var principlesTemplate string

const usage = `Usage
  git desk init      Set up your personal planning worktree
  git desk go        Open a shell in the desk worktree
  git desk skill     Write .agents/skills/desk.md in the current directory
  git desk skill -g  Write ~/.agents/skills/desk/SKILL.md
  git desk skill.md  Print the Markdown usage guide
  git desk help      Show this help
  git desk -h        Show this help
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "git desk:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	switch {
	case len(args) == 0, len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help"):
		_, err := io.WriteString(out, usage)
		return err
	case len(args) == 1 && args[0] == "init":
		return initDesk(out)
	case len(args) == 1 && args[0] == "go":
		return openDeskShell(out)
	case len(args) == 1 && args[0] == "skill", len(args) == 2 && args[0] == "skill" && args[1] == "-g":
		path, err := writeSkill(len(args) == 2)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, "Wrote", path)
		return err
	case len(args) == 1 && args[0] == "skill.md":
		_, err := io.WriteString(out, skillMarkdown)
		return err
	default:
		return fmt.Errorf("unknown command. Run git desk help for usage")
	}
}
