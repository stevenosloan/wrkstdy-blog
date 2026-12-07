---
id: journal
summary: "Trip entries: in the order it happened, past tense, photos carry the story, exact names for places and species."
depends_on: [voice-core, punctuation, photo-captions]
status: draft
checks:
  - id: species-capitalized
    pattern: '\b[A-Z][a-z''-]+ (Crane|Woodpecker|Ibis|Stork|Kinglet|Heron|Egret|Warbler|Sparrow|Hawk|Owl|Bittern|Squirrel)s?\b'
    message: species names are lowercase, except the proper nouns in them
    severity: warn
---

# Journal entries

### In the order it happened

Open on why I went and when, in a sentence or two, then follow the trip. Headings name a place or a stretch of time ("Cranes before sunset", "A day on the water"), not a topic.

Why: a trip is a story, and the reader follows it the way I did. There's no overview to give.
When unsure: if a section could move earlier or later without changing anything, the headings are topics. Make them stops.

### First person, past tense

"The night I drove in, I had a little time before sunset..."

Why: it already happened, and it happened to me.

### Photos carry it; prose sets them up

The text says what a photo can't: what I was looking for, what the guide pointed out, how it felt to see it. A run of photos from one place goes in a mosaic.

Why: it's a photo log first. Prose that describes the photo repeats it.
When unsure: read the paragraph without its photos. If it still makes sense, it's doing its job.

### Name the bird, name the place

The species and the exact spot: "a pair of sandhill cranes on the Mizelle Prairie", not "some birds out in the marsh". Species are lowercase, except the proper nouns in them (Bachman's sparrow).

Why: the name is what someone searching for that place or bird is looking for, and what I'll want when I look back.
When unsure: if I'm not sure of the ID, say so ("a kinglet, I think ruby-crowned").

### End on something I noticed

Close on an observation from the trip, not a takeaway or a recap.

Why: a trip doesn't need a lesson. The last thing I noticed is the better ending.
