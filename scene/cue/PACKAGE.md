# scene/cue

rg search terms: cue, cues.json, cue sheet, sound, maker, beat, call, breath, touch, shed,
sound effect, mix, version

**What it is.** A film's cue sheet: everything in a shot that can be heard. What draws the
picture writes it and what makes the sound reads it, and both go by these types, so that
they can't differ. `Read` and `Write` refuse a version or a field they don't know, by name,
and whatever can be refused without knowing which creatures and sounds there are.

    {"version": 1, "seconds": 12, "makers": [{"who": "it", "kind": "eagle",
     "calls": [{"at": 3, "for": 1.4, "force": 0.9, "say": "scream"}]}]}

**What it isn't.** It makes no sound and knows no creature. Whether a creature has a call,
a breath or feet is for the reader that has a book of them.

**Where it sits.** Used by `manufactory`, which writes, and `glasspack`, which reads. It
imports only the standard library.

**Start reading at.** `cue.go`.
