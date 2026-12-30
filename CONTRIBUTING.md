# Helping with Scrith

You're welcome here, and you don't have to know all of it. Most packages can be read in an
afternoon and made better on their own.

The [front page](README.md) says what Scrith is for, and [PACKAGES.md](PACKAGES.md) has every
package in plain words. If an agent is working with you, [this page](AGENTS.md) is for it.

## Is it for here?

Scrith knows about shapes, and what they're made of, and about light, air, water and fire. It
doesn't know what a teapot is. How to make one is for
[Manufactory](https://github.com/slayer-engine/manufactory). The room it stands in, and the
picture of it, are for [Slayer](https://github.com/slayer-engine/slayer). Files of models and
sets go in [Assets](https://github.com/slayer-engine/assets).

If you're thinking of something large, like another way to make the sea, tell us first. Say what
equations it stands on, what you'd measure it against, and what it would say no to. A page is
plenty.

## What we ask of the code

- **It's in metres and seconds, with y up,** and x to the right. If a package needs it otherwise,
  its page says so.
- **Every number says where it comes from.** It was measured, and here's by whom. Or it was
  worked out, like this. Or somebody picked it because it looked right, and that's fine as long
  as it says so.
- **It says no.** If it can't do what it's asked, it gives back an error that says what's wrong,
  and nothing half made.
- **The same question gets the same answer.** Nothing depends on the time of day. Whatever looks
  like chance comes from a number you gave it.

## What we ask of the tests

Test it against something you know by another road: a formula, a measurement, a cube that you can
work out on paper. If a test does the same sum as the code, they'll both be wrong together.

Each test comes with another one that shows it can fail, and each has a short header.
[The page about headers](doc/test-schema.md) has one to copy.

## Before you send it

Work on a branch. You need the version of Go that's in `go.mod`, and
[`game`](https://github.com/the-vorrh/game), which we build, check and release with. Its `lint`
goes over the code and the words, and its `sweep` looks for what mustn't be published. Then run
these:

```sh
go vet ./that/package
go test -race -count=1 ./that/package
go test -count=1 -cover ./that/package    # every line you changed has been run
go tool testaudit lint ./that/package     # every test has its opposite, and its header
game run test-hot                         # if you changed maths, scene/thing or scene/shape
game lint
game sweep                                # it reads the commit, so commit first
```

Tests that draw take turns on the graphics card. They go through `game run cover-metal`, one lot
at a time.

If you've added a package, or changed what one does, say so on its page and in
[PACKAGES.md](PACKAGES.md). An example that runs is worth more than either.
