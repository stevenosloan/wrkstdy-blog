package hooks

import (
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// protected is the branch that deploys the site when pushed.
const protected = "main"

// pushValued are git push options that take their value as the next word.
var pushValued = flags("-o", "--push-option", "--repo", "--receive-pack", "--exec")

// gitValued are git's global options (before the subcommand) that take a value.
var gitValued = flags("-c", "--git-dir", "--work-tree", "--namespace")

// Push returns why command would push to main, or "" if it wouldn't. cwd is
// where it runs, and branch reports the branch checked out in a folder
// (CurrentBranch, or a fake in tests).
//
// It denies a push that names main (main, +main, HEAD:main, refs/heads/main),
// pushes HEAD or @ while on main, pushes every branch (--all, --mirror), or has
// no refspec while on main.
func Push(command, cwd string, branch func(dir string) string) string {
	reason := ""
	visit(command, func(args []word) {
		if reason != "" {
			return
		}
		switch path.Base(args[0].text) {
		case "cd":
			if len(args) > 1 && !args[1].dynamic {
				cwd = within(cwd, args[1].text)
			}
		case "git":
			reason = checkPush(args[1:], cwd, branch)
		}
	})
	return reason
}

// checkPush looks at the arguments of one git command.
func checkPush(args []word, cwd string, branch func(string) string) string {
	for len(args) > 0 && strings.HasPrefix(args[0].text, "-") {
		opt := args[0].text
		args = args[1:]
		if len(args) == 0 {
			break
		}
		if opt == "-C" {
			cwd = within(cwd, args[0].text)
			args = args[1:]
		} else if gitValued[opt] {
			args = args[1:]
		}
	}
	if len(args) == 0 || args[0].text != "push" {
		return ""
	}

	var opts []string
	var positional []word
	for rest := args[1:]; len(rest) > 0; rest = rest[1:] {
		a := rest[0]
		if !strings.HasPrefix(a.text, "-") {
			positional = append(positional, a)
			continue
		}
		opts = append(opts, a.text)
		if pushValued[a.text] && len(rest) > 1 {
			rest = rest[1:]
		}
	}
	for _, f := range opts {
		if f == "--all" || f == "--mirror" {
			return "pushes every branch, including " + protected
		}
	}

	var refspecs []word
	if len(positional) > 1 {
		refspecs = positional[1:] // the first positional is the remote
	}
	onMain := branch(cwd) == protected
	for _, r := range refspecs {
		if r.dynamic {
			continue // decided when it runs; nothing to check here
		}
		// A refspec is src:dst, or a name that's both; a leading + forces it.
		dst := strings.TrimPrefix(r.text, "+")
		if i := strings.LastIndex(dst, ":"); i >= 0 {
			dst = dst[i+1:]
		}
		switch {
		case dst == protected || dst == "refs/heads/"+protected:
			return "pushes to " + protected
		case (dst == "HEAD" || dst == "@") && onMain:
			return "pushes HEAD, and the checkout in " + cwd + " is on " + protected
		}
	}
	if len(refspecs) == 0 && onMain {
		return "the checkout in " + cwd + " is on " + protected + ", so a bare push goes to " + protected
	}
	return ""
}

// within resolves dir against cwd, the way cd and git -C do.
func within(cwd, dir string) string {
	if filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(cwd, dir)
}

// CurrentBranch is the branch checked out in dir, or "" if there's none (a
// detached HEAD, or not a git checkout).
func CurrentBranch(dir string) string {
	out, err := exec.Command("git", "-C", dir, "symbolic-ref", "--short", "-q", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
