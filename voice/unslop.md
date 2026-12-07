---
id: unslop
summary: "AI tells to cut: puffed-up significance, AI vocabulary, \"serves as\", \"not just X but Y\", forced threes, filler, chatbot leftovers."
depends_on: [voice-core]
status: accepted
checks:
  - id: ai-vocabulary
    pattern: '(?i)\b(additionally|crucial|delv(e|es|ing)|tapestry|testament|pivotal|vibrant|intricate|interplay|showcas\w*|underscor\w*|(?-i:foster\w*)|seamless\w*|leverag\w*|utiliz\w*)\b'
    message: an AI-vocabulary word; use the plain one, or say the specific thing
    severity: warn
  - id: copula-avoidance
    pattern: '(?i)\b(serves|stands|functions|acts) as\b|\bboasts\b'
    message: say "is" or "has"
    severity: warn
  - id: negative-parallelism
    pattern: "(?i)\\bnot (just|only|merely) [^.]{1,60}, (but|it's)\\b|\\bit's not about\\b"
    message: '"not just X, but Y" reads as AI; state the point'
    severity: warn
  - id: filler
    pattern: "(?i)\\b(in order to|due to the fact that|at this point in time|it is important to note|it's worth noting|has the ability to)\\b"
    message: filler; cut it or use the short form ("to", "because", "can")
  - id: chatbot-leftovers
    pattern: "(?i)(I hope this helps|let me know if|great question|you're absolutely right|certainly!)"
    message: a chatbot reply leftover
  - id: generic-close
    pattern: '(?i)\b(in conclusion|the future looks bright|exciting times)\b'
    message: a generic close; end on what the reader takes away
  - id: curly-quotes
    pattern: '[“”‘’]'
    message: type straight quotes; the typographer curls them
    severity: warn
---

# Unslop

AI prose has tells, mostly from reaching for the safe phrase instead of the specific one. Cut them from my drafts and from anything AI helped with.

### Don't puff it up

No "a pivotal moment", "a testament to", "reflects a broader shift", and no trailing "-ing" commentary ("..., highlighting the need for...").

Why: it claims a weight the post hasn't earned.
When unsure: delete the clause about what it *signifies*. If nothing is lost, it stays deleted. Reasons for a choice aren't puffery; they stay (see voice-core).

### Plain words

Not delve, crucial, vibrant, foster, showcase, leverage, utilize, or abstract nouns like paradigm, primitive, or north star. Say "is" and "has", not "serves as" or "boasts".

Why: these words cluster in AI text. One is a coincidence; three in a paragraph is a tell.

### No stock shapes

No "not just X, but Y". Don't force a list into three. Pick one name for a thing and repeat it. "From X to Y" only on a real scale ("from 5 MB to 400 KB").

Why: they sound finished and say less than the plain sentence.
When unsure: drop the weakest item in a list of three and see if it reads better.

### No filler or borrowed authority

"In order to" is "to". No "experts say" or "many developers find": name the source or say it's my take. No chatbot leftovers ("I hope this helps", "As of my last update").

Why: each one stretches a sentence or dodges owning it.

### Clean isn't human

Sentence case headings, no decorative emoji, and no bold label that restates its line ("**Performance:** Performance improved..."). A bold lead-in sentence followed by new detail is fine. Then read it out loud: if every sentence is the same length and none of them sounds like an opinion, it still reads as AI.

Why: cutting slop leaves sterile prose; voice-core is what puts the person back.
When unsure: ask "what makes this obviously AI?", answer it, and fix that.
