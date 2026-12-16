package hooks

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// byName stop every process that matches a name or pattern.
var byName = map[string]bool{"pkill": true, "killall": true}

// lookups find processes by name; piped into kill, they pick what it stops.
var lookups = []string{"pgrep", "pidof", "ps"} // a list, not a map, so the message is the same every run

var pid = regexp.MustCompile(`^-?[0-9]+$`)

// Kill returns why command would stop processes by name or pattern, or "" if
// it wouldn't. AI sessions share the machine with the developer's own
// `mage serve`, so they stop only the PIDs they started.
//
// It denies pkill and killall; kill given a name, or a PID of 1 or lower (0
// and negative numbers signal whole process groups, -1 every process); and
// kill in the same command as ps (unless given -p), pgrep or pidof. It allows kill with numeric
// PIDs, kill -l, and PIDs from a variable or substitution (`kill $PID`,
// `kill $(lsof -t ...)`, `lsof -t ... | xargs kill`).
func Kill(command string) string {
	reason := ""
	seen := map[string]bool{}
	visit(command, func(args []word) {
		name := path.Base(args[0].text)
		if name != "ps" || !byPID(args[1:]) {
			seen[name] = true
		}
		if reason == "" {
			reason = checkKill(name, args[1:])
		}
	})
	if reason != "" {
		return reason
	}
	if seen["kill"] {
		for _, name := range lookups {
			if seen[name] {
				return "`" + name + "` and `kill` in one command pick processes by name"
			}
		}
	}
	return ""
}

func checkKill(name string, args []word) string {
	if byName[name] {
		return "`" + name + "` stops every process that matches a name or pattern"
	}
	if name != "kill" {
		return ""
	}
	for _, a := range args {
		if a.text == "-l" || a.text == "-L" {
			return "" // lists signals; stops nothing
		}
	}
	for _, t := range targets(args) {
		if t.text == "{}" || strings.HasPrefix(t.text, "%") {
			continue // an xargs placeholder or a job
		}
		if t.dynamic {
			// A variable or substitution: fine if it's the whole word, or
			// beside digits. A leading - makes it a process group (-$$), and
			// any other text a name.
			if strings.HasPrefix(t.text, "-") {
				return "`kill -...` with a variable signals a whole process group"
			}
			if strings.Trim(t.text, "0123456789") != "" {
				return "`kill` with `" + t.text + "` and a variable names a process instead of a PID"
			}
			continue
		}
		if !pid.MatchString(t.text) {
			return "`kill " + t.text + "` names a process instead of a PID"
		}
		if n, err := strconv.Atoi(t.text); err != nil || n <= 1 {
			return "`kill " + t.text + "` signals a whole process group or every process"
		}
	}
	return ""
}

// byPID reports whether ps reads only processes it's given with -p, as in
// `ps -o ppid= -p <pid>`: that looks at known PIDs rather than finding
// processes by name. Any other flag (-A, -e, aux, ...) could list them all.
func byPID(args []word) bool {
	pid := false
	for i := 0; i < len(args); i++ {
		switch t := args[i].text; {
		case t == "-p" || t == "--pid":
			pid = true
			i++ // the PIDs
		case t == "-o":
			i++ // the format
		case strings.HasPrefix(t, "-p"):
			pid = true
		case strings.HasPrefix(t, "-o"):
		default:
			return false
		}
	}
	return pid
}

// targets are the PIDs or names a kill command signals. The first dash
// argument is the signal (-9, -TERM, or -s/-n with a value); every later
// argument is a target, so in `kill -9 -1` the -1 is one.
func targets(args []word) []word {
	switch {
	case len(args) > 0 && (args[0].text == "-s" || args[0].text == "-n"):
		args = args[min(2, len(args)):]
	case len(args) > 0 && len(args[0].text) > 1 && args[0].text[0] == '-' && args[0].text != "--":
		args = args[1:]
	}
	if len(args) > 0 && args[0].text == "--" {
		args = args[1:]
	}
	return args
}
