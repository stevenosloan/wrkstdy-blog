package hooks

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// event is the part of Claude Code's PreToolUse input the hooks read.
type event struct {
	Cwd       string `json:"cwd"`
	ToolInput struct {
		Command string `json:"command"`
	} `json:"tool_input"`
}

// decision is the output that denies a tool call, with the reason Claude sees.
type decision struct {
	HookSpecificOutput struct {
		HookEventName            string `json:"hookEventName"`
		PermissionDecision       string `json:"permissionDecision"`
		PermissionDecisionReason string `json:"permissionDecisionReason"`
	} `json:"hookSpecificOutput"`
}

// Run reads a PreToolUse event from in and, if the named check ("push" or
// "kill") denies its Bash command, writes the decision to out. Writing nothing
// lets the command go ahead. Input it can't read, or a command that can't be
// parsed, is let through: the shell would reject it too.
func Run(check string, in io.Reader, out io.Writer) error {
	var ev event
	if err := json.NewDecoder(in).Decode(&ev); err != nil {
		return nil
	}
	command, cwd := ev.ToolInput.Command, ev.Cwd
	if cwd == "" {
		cwd = "."
	}

	var reason string
	switch check {
	case "push":
		if !strings.Contains(command, "push") {
			return nil
		}
		if r := Push(command, cwd, CurrentBranch); r != "" {
			reason = fmt.Sprintf("Blocked: this command %s. Never push directly to main (it deploys the site). "+
				"Create a branch (<type>/<topic>, see the new-branch skill), push that, and open a PR.", r)
		}
	case "kill":
		if !strings.Contains(command, "kill") {
			return nil
		}
		if r := Kill(command); r != "" {
			reason = fmt.Sprintf("Blocked: %s, which can stop the developer's own servers. "+
				"Stop only the PIDs you started: note them with `lsof -nP -iTCP:<port> -sTCP:LISTEN -t` "+
				"and `kill <pid>` (see the verify-change skill).", r)
		}
	default:
		return fmt.Errorf("unknown check %q: want push or kill", check)
	}
	if reason == "" {
		return nil
	}

	var d decision
	d.HookSpecificOutput.HookEventName = "PreToolUse"
	d.HookSpecificOutput.PermissionDecision = "deny"
	d.HookSpecificOutput.PermissionDecisionReason = reason
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false) // keep <port> readable rather than \u003cport\u003e
	return enc.Encode(d)
}
