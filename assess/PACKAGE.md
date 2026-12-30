# assess

rg search terms: assess, Criterion, Suite, Finding, Severity, Region, Measurement, Hint, Remedy, Amount, Report, Delta, Improved, Progress, Subject, PartsIn, PartRef, ParamSpec

**What it is.** It says what's wrong with something: where, by how much, how bad that is, and
what you could do about it. It never refuses anything. You get a list to work down, and when
you've changed something you can ask whether that made it better. A person can read it, and so
can a program. In [the example](example_test.go) somebody has put a cup down so hard that it's
in the table.

**By name.** A `Criterion` looks for one kind of trouble, and a `Suite` is a few of them
together. What comes back is a `Report`, which is a list of `Finding`s. Each has a `Severity`, a
`Region` (the place), a `Measurement` (how much there is, and how much is allowed) and a `Hint`.
Where what the hint asks for can be put in a number, it's in `Remedy`: how far to move the cup.
`Subject.PartsIn` gives you the parts that are in a finding's region, and `Report.Delta`
compares a report with the one before it.

**Where it sits.** Under everything here that judges a shape: `scene/shape/warp`, whose groups
can assess themselves, and `printcheck`. Manufactory has suites ready made: for cars,
turbomachinery, rigs, instruments, an animal's coat, and more. What can't be made at all isn't
a finding. The constructors refuse that themselves.

**Start reading at.** `assess.go` for all the names above; `parametric.go` for things that are
made from a few numbers; `health.go` for counts that say a recipe has run away or stalled.
