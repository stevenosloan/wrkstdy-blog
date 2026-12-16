"""Shell parsing shared by the PreToolUse hooks.

Reads a command the way the shell does, roughly: quoted text and heredoc
bodies are data, substitutions and `bash -c` strings are commands, and
wrappers (`sudo`, `env`, `nohup`, ...) are looked past. `commands` gives every
simple command in a string; `program` strips what comes before the real one.
"""
import os
import re
import shlex

SHELLS = {"bash", "sh", "zsh"}
# Words that come before the command they run. Values: flags of the wrapper
# that take a separate value, and how many plain arguments it takes first.
WRAPPERS = {
    "sudo": ({"-u", "-g", "-C", "-D", "-h", "-p", "-U"}, 0),
    "xargs": ({"-I", "-n", "-P", "-L", "-s", "-d", "-E", "-a"}, 0),
    "env": ({"-u", "-C", "-S"}, 0),
    "nice": ({"-n"}, 0),
    "timeout": ({"-s", "-k", "--signal", "--kill-after"}, 1),
    "watch": ({"-n", "-d", "--interval"}, 0),
    "command": (set(), 0),
    "exec": (set(), 0),
    "nohup": (set(), 0),
    "time": (set(), 0),
    "builtin": (set(), 0),
}
KEYWORDS = {"if", "then", "else", "elif", "while", "until", "do", "!", "{", "}"}
SEPARATORS = {";", "&", "&&", "|", "||", "|&", "(", ")", ";;"}


def strip_heredocs(text):
    """Drop heredoc bodies: their lines are data for the command, not commands."""
    out, pending = [], []
    for line in text.split("\n"):
        if pending:
            delim, dash = pending[0]
            if (line.lstrip("\t") if dash else line) == delim:
                pending.pop(0)
            continue
        out.append(line)
        for m in re.finditer(r"<<(-?)\s*(['\"]?)([A-Za-z_][A-Za-z0-9_]*)\2", line):
            pending.append((m.group(3), m.group(1) == "-"))
    return "\n".join(out)


def normalize(text):
    """Read backticks as $(...), and make single-quoted text inert: the shell
    runs nothing inside single quotes, so neither does this check."""
    out, quote, backtick, i = [], None, False, 0
    while i < len(text):
        c = text[i]
        if quote == "'":
            quote = None if c == "'" else quote
            out.append({"`": "\x01", "$": "\x02"}.get(c, c))
        elif c == "\\" and i + 1 < len(text):
            out.append(" " if text[i + 1] == "\n" else text[i : i + 2])  # escapes; line continuations
            i += 1
        elif c == "`":
            out.append(")" if backtick else "$(")
            backtick = not backtick
        else:
            if c in "'\"" and quote in (None, c):
                quote = None if quote else c
            out.append(c)
        i += 1
    return "".join(out)


def tokens(text):
    """Shell words and operators; quoted text stays one word, quotes removed."""
    text = normalize(text)
    # File-descriptor redirects: drop `2>&1`, `>&2` and `1>&-` whole, and the
    # leading fd of `2>/dev/null`, so their digits aren't read as arguments
    # (a `kill 4321 2>&1` would otherwise look like `kill 1`).
    text = re.sub(r"(?<![^\s;&|(])\d*[<>]&(?:\d+|-)", " ", text)
    text = re.sub(r"(?<![^\s;&|(])\d+(?=>>|>|<)", "", text)
    lex = shlex.shlex(text.replace("\n", " ; "), posix=True, punctuation_chars=";&|()<>")
    lex.whitespace_split = True
    lex.commenters = ""
    out = []
    for t in lex:
        # shlex runs adjacent operators together (`);`): split them apart.
        if t and set(t) <= set(";&|()<>"):
            out += re.findall(r"&&|\|\||\|&|;;|>>|<<|[<>]&|[;&|()<>]", t)
        else:
            out.append(t)
    return out


def substitutions(word):
    """The text inside each $(...) in a word, balanced."""
    out, i = [], word.find("$(")
    while i != -1:
        depth, j = 0, i + 1
        while j < len(word):
            depth += {"(": 1, ")": -1}.get(word[j], 0)
            if depth == 0:
                break
            j += 1
        out.append(word[i + 2 : j])
        i = word.find("$(", j)
    return out


def commands(text):
    """Every simple command in a shell string, including those in substitutions."""
    words, out, cmd, i = tokens(strip_heredocs(text)), [], [], 0
    while i < len(words):
        w = words[i]
        if w == "$" and i + 1 < len(words) and words[i + 1] == "(":
            depth, j = 0, i + 1  # an unquoted $( ... ): one word in this command
            while j < len(words):
                depth += {"(": 1, ")": -1}.get(words[j], 0)
                if depth == 0:
                    break
                j += 1
            out += commands(" ".join(shlex.quote(t) if t not in SEPARATORS else t for t in words[i + 2 : j]))
            cmd.append("$SUB")
            i = j + 1
            continue
        if w in SEPARATORS or re.fullmatch(r"[<>&\d]*[<>][&\d]*", w):
            if w in SEPARATORS:
                out.append(cmd)
                cmd = []
            elif i + 1 < len(words) and not re.fullmatch(r"&?\d*", words[i + 1] or "x"):
                i += 1  # a redirection's file name
            i += 1
            continue
        for inner in substitutions(w):
            out += commands(inner)
        cmd.append(w)
        i += 1
    out.append(cmd)
    return [c for c in out if c]


def program(words):
    """The command a simple command runs, past env assignments, keywords and wrappers."""
    while words:
        name = os.path.basename(words[0])
        if re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*=.*", words[0]) or words[0] in KEYWORDS:
            words = words[1:]
        elif name in WRAPPERS:
            valued, plain = WRAPPERS[name]
            words = words[1:]
            while words and words[0].startswith("-") and words[0] != "--":
                words = words[2:] if words[0] in valued else words[1:]
            if words and words[0] == "--":
                words = words[1:]
            words = words[plain:]
        else:
            return words
    return words
