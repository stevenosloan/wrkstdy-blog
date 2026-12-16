package hooks

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// fakeBranch has /main checked out on main and every other folder on a
// feature branch, so tests don't need a real git checkout.
func fakeBranch(dir string) string {
	if dir == "/main" {
		return "main"
	}
	return "chore/x"
}

func TestPush(t *testing.T) {
	tests := []struct {
		cwd, command string
		deny         bool
	}{
		// Naming main, from anywhere.
		{"/feature", "git push origin main", true},
		{"/feature", `git push origin "main"`, true},
		{"/feature", "git push origin +HEAD:main", true},
		{"/feature", "git push origin feature:refs/heads/main", true},
		{"/feature", "git push --all", true},
		{"/feature", "git push --mirror origin", true},
		// Wrapped, or inside another command.
		{"/feature", `bash -c "git push origin main"`, true},
		{"/feature", `bash -e -c 'git push origin main'`, true},
		{"/feature", "command git push origin main", true},
		{"/feature", "nohup git push origin main &", true},
		{"/feature", "env FOO=1 git push origin main", true},
		{"/feature", "echo $(git push origin main)", true},
		{"/feature", `eval "git push origin main"`, true},
		{"/feature", "sh -lc 'git push origin main'", true},
		{"/feature", "git push origin main\nfoo() {", true},          // line 2 can't be parsed; line 1 still runs
		{"/feature", "echo ok\ngit push origin main\nif then", true}, // same, two lines before
		// On main: HEAD, a bare push, and options that take a value.
		{"/main", "git push origin HEAD", true},
		{"/main", "git push origin @", true},
		{"/main", "git push", true},
		{"/main", "git push -o ci.skip origin", true},
		{"/main", "git push --repo origin", true},
		{"/feature", "cd /main && git push", true},
		{"/", "git -C main push", true},
		// Allowed.
		{"/main", "git -C /feature push origin HEAD", false},
		{"/feature", "git push -u origin chore/ai-playbook", false},
		{"/feature", "git push origin HEAD", false},
		{"/feature", "git push", false},
		{"/feature", `git commit -m "never git push origin main"`, false},
		{"/feature", "git commit -m \"$(cat <<'EOF'\nnever git push origin main\nEOF\n)\"", false},
		{"/feature", "cat <<EOF\ngit push origin main\nEOF", false},
		{"/feature", "git push origin $BRANCH", false},
		{"/feature", "git status && git log", false},
		// Can't be parsed: let through, the shell would reject it too.
		{"/main", `git push "unterminated`, false},
	}
	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			reason := Push(tt.command, tt.cwd, fakeBranch)
			if got := reason != ""; got != tt.deny {
				t.Errorf("Push(%q) in %s = %q, want deny %v", tt.command, tt.cwd, reason, tt.deny)
			}
		})
	}
}

func TestKill(t *testing.T) {
	tests := []struct {
		command string
		deny    bool
	}{
		{"pkill -f mage", true},
		{"killall go", true},
		{"sudo pkill x", true},
		{`bash -c "pkill mage"`, true},
		{"echo $(pkill mage)", true},
		{"for f (a b) pkill $f", true}, // zsh only: bash can't parse it
		{"kill mage", true},
		{"kill 1", true},
		{"kill 0", true},
		{"kill -9 -1", true},
		{"kill 1>/dev/null 1", true},
		{"kill -s TERM 1", true},
		{`kill "1"`, true},
		{"ps aux | grep mage | awk '{print $2}' | xargs kill", true},
		{"kill $(pgrep mage)", true},
		{"ps -ax | grep mage && kill 4321", true},
		{"ps -p 1 -A | grep mage | awk '{print $1}' | xargs kill", true},
		{"sh -lc 'pkill mage'", true},
		{"kill -- -$$", true},
		{"kill -9 -$(echo 1)", true},
		{"kill mage$X", true},
		// Allowed.
		{"kill 4321 2>&1", false},
		{"kill $PID >/dev/null 2>&1", false},
		{"kill 4321 2>/dev/null", false},
		{"kill 51016 50833", false},
		{"kill -9 51016", false},
		{"kill $PID", false},
		{`kill "$PID"`, false},
		{"kill $(lsof -nP -iTCP:1314 -sTCP:LISTEN -t)", false},
		{"lsof -nP -iTCP:1314 -sTCP:LISTEN -t | xargs kill", false},
		{"kill %1", false},
		{"kill 1$X", false}, // digits beside a variable: still a PID
		{"kill 58569 $(ps -o ppid= -p 58569)", false},
		{`PID=$(lsof -nP -iTCP:1314 -sTCP:LISTEN -t); kill $PID $(ps -o ppid= -p $PID)`, false},
		{"kill -l", false},
		{`git commit -m "no pkill here"`, false},
		{"cat <<'EOF'\npkill mage\nEOF", false},
	}
	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			reason := Kill(tt.command)
			if got := reason != ""; got != tt.deny {
				t.Errorf("Kill(%q) = %q, want deny %v", tt.command, reason, tt.deny)
			}
		})
	}
}

func TestRun(t *testing.T) {
	input := func(command string) *strings.Reader {
		b, _ := json.Marshal(map[string]any{"cwd": "/", "tool_input": map[string]string{"command": command}})
		return strings.NewReader(string(b))
	}

	var out bytes.Buffer
	if err := Run("kill", input("pkill mage"), &out); err != nil {
		t.Fatal(err)
	}
	var d decision
	if err := json.Unmarshal(out.Bytes(), &d); err != nil {
		t.Fatalf("output %q isn't a decision: %v", out.String(), err)
	}
	if d.HookSpecificOutput.PermissionDecision != "deny" || !strings.Contains(d.HookSpecificOutput.PermissionDecisionReason, "pkill") {
		t.Errorf("decision = %+v, want a deny that names pkill", d.HookSpecificOutput)
	}

	for _, tc := range []struct{ check, command string }{
		{"kill", "kill 4321"},
		{"push", "git status"},
		{"kill", "echo nothing to stop"},
	} {
		out.Reset()
		if err := Run(tc.check, input(tc.command), &out); err != nil || out.Len() > 0 {
			t.Errorf("Run(%s, %q) wrote %q, err %v; want nothing", tc.check, tc.command, out.String(), err)
		}
	}

	out.Reset()
	if err := Run("kill", strings.NewReader("not json"), &out); err != nil || out.Len() > 0 {
		t.Errorf("unreadable input: wrote %q, err %v; want nothing", out.String(), err)
	}
	if err := Run("chmod", input("ls"), &out); err == nil {
		t.Error("Run with an unknown check: err = nil, want one")
	}
}
