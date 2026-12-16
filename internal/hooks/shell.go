// Package hooks holds Claude Code's PreToolUse hooks for Bash commands: one
// denies pushes to main, the other stopping processes by name. cmd/hook runs
// them, and .claude/settings.json wires it up.
//
// Commands are parsed with mvdan.cc/sh, the parser behind shfmt, so quoted
// text and heredoc bodies are data, not commands, while substitutions,
// `bash -c` strings and wrapped commands (`env`, `nohup`, `sudo`, ...) are
// checked too.
package hooks

import (
	"errors"
	"path"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// word is one argument of a command, as the shell would pass it. dynamic
// marks a word that holds a variable or a substitution: its value isn't known
// until the shell runs, so text holds only its literal parts.
type word struct {
	text    string
	dynamic bool
}

// shells run the string after their -c flag as a command.
var shells = map[string]bool{"bash": true, "sh": true, "zsh": true}

// wrapper is a command that runs the command after it, like `nohup git push`.
// valued lists its flags that take a separate value; plain is how many
// arguments it takes before the command (timeout's duration).
type wrapper struct {
	valued map[string]bool
	plain  int
}

func flags(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

var wrappers = map[string]wrapper{
	"sudo":    {valued: flags("-u", "-g", "-C", "-D", "-h", "-p", "-U")},
	"xargs":   {valued: flags("-I", "-n", "-P", "-L", "-s", "-d", "-E", "-a")},
	"env":     {valued: flags("-u", "-C", "-S")},
	"nice":    {valued: flags("-n")},
	"timeout": {valued: flags("-s", "-k", "--signal", "--kill-after"), plain: 1},
	"watch":   {valued: flags("-n", "-d", "--interval")},
	"command": {},
	"exec":    {},
	"nohup":   {},
	"time":    {},
	"builtin": {},
}

var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// shortC matches a cluster of short flags that includes -c, like -lc or -ec.
var shortC = regexp.MustCompile(`^-[A-Za-z]*c[A-Za-z]*$`)

// parse reads src as bash, then as zsh (the developer's shell) if bash can't.
// If neither can read all of it, it reads the lines before the error instead:
// the shell runs those before it reaches the bad line. It fails only when the
// first line can't be read, since then nothing runs.
func parse(src string) (*syntax.File, error) {
	var err error
	line := uint(0) // the furthest line either parser got to
	for _, lang := range []syntax.LangVariant{syntax.LangBash, syntax.LangZsh} {
		f, perr := syntax.NewParser(syntax.Variant(lang)).Parse(strings.NewReader(src), "")
		if perr == nil {
			return f, nil
		}
		err = perr
		if pos, ok := errorPos(perr); ok && pos.Line() > line {
			line = pos.Line()
		}
	}
	if line <= 1 {
		return nil, err
	}
	lines := strings.SplitAfter(src, "\n")
	return parse(strings.Join(lines[:min(line-1, uint(len(lines)))], ""))
}

// errorPos is where a parse error happened, if err says.
func errorPos(err error) (syntax.Pos, bool) {
	var value syntax.ParseError
	if errors.As(err, &value) {
		return value.Pos, true
	}
	var ptr *syntax.ParseError
	if errors.As(err, &ptr) {
		return ptr.Pos, true
	}
	return syntax.Pos{}, false
}

// visit calls f with every simple command in src, in order, with wrappers
// stripped: those in pipelines and lists, in substitutions, and in the
// strings given to `bash -c` and `eval`. It returns an error only if src
// can't be parsed; a nested string that can't be parsed is skipped, since the
// shell would reject it too.
func visit(src string, f func(args []word)) error {
	file, err := parse(src)
	if err != nil {
		return err
	}
	syntax.Walk(file, func(node syntax.Node) bool {
		call, ok := node.(*syntax.CallExpr)
		if !ok {
			return true
		}
		args := program(words(call.Args))
		if len(args) == 0 {
			return true
		}
		f(args)
		switch name := path.Base(args[0].text); {
		case shells[name] && len(args) > 2:
			// -c can come after other flags (bash -e -c '...') or with them
			// (sh -lc '...'); the string follows it.
			for i, a := range args[1 : len(args)-1] {
				if shortC.MatchString(a.text) && !args[i+2].dynamic {
					visit(args[i+2].text, f)
					break
				}
			}
		case name == "eval":
			var parts []string
			for _, a := range args[1:] {
				parts = append(parts, a.text)
			}
			visit(strings.Join(parts, " "), f)
		}
		return true
	})
	return nil
}

// program strips what comes before the command that actually runs:
// assignments (`env FOO=1 git ...`) and wrappers with their flags.
func program(args []word) []word {
	for len(args) > 0 {
		first := args[0]
		if !first.dynamic && assignment.MatchString(first.text) {
			args = args[1:]
			continue
		}
		w, ok := wrappers[path.Base(first.text)]
		if !ok || first.dynamic {
			return args
		}
		args = args[1:]
		for len(args) > 0 && strings.HasPrefix(args[0].text, "-") && args[0].text != "--" {
			if w.valued[args[0].text] && len(args) > 1 {
				args = args[2:]
			} else {
				args = args[1:]
			}
		}
		if len(args) > 0 && args[0].text == "--" {
			args = args[1:]
		}
		args = args[min(w.plain, len(args)):]
	}
	return args
}

func words(ws []*syntax.Word) []word {
	out := make([]word, len(ws))
	for i, w := range ws {
		out[i] = literal(w)
	}
	return out
}

// literal is the text the shell passes for w, with quotes removed. Any
// variable, substitution or other expansion marks the word dynamic.
func literal(w *syntax.Word) word {
	var b strings.Builder
	dynamic := false
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(unescape(p.Value, ""))
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if lit, ok := inner.(*syntax.Lit); ok {
					b.WriteString(unescape(lit.Value, "\"\\$`\n"))
				} else {
					dynamic = true
				}
			}
		default:
			dynamic = true
		}
	}
	return word{text: b.String(), dynamic: dynamic}
}

// unescape removes the backslashes the shell would: before any character
// outside quotes (only is ""), or before the characters in only inside
// double quotes. A backslash before a newline joins the lines.
func unescape(s, only string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && (only == "" || strings.IndexByte(only, s[i+1]) >= 0) {
			i++
			if s[i] == '\n' {
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
