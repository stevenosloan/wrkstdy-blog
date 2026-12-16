// Command hook is Claude Code's PreToolUse hook for Bash commands, wired up in
// .claude/settings.json:
//
//	go -C "$CLAUDE_PROJECT_DIR" run ./cmd/hook push   # denies pushes to main
//	go -C "$CLAUDE_PROJECT_DIR" run ./cmd/hook kill   # denies stopping processes by name
//
// The checks live in internal/hooks.
package main

import (
	"fmt"
	"os"

	"wrkstdy.com/site/internal/hooks"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: hook push|kill")
		os.Exit(2)
	}
	if err := hooks.Run(os.Args[1], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
