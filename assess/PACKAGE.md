# assess

Package `assess` defines the shared, non-fatal spatial assessment and recursive
refinement framework used across Scrith, Manufactory, Rigs, and Slayer.

Every domain family — vehicle coachwork, turbomachinery, propulsion, aircraft,
bioforms, print verification, and character rigs — reports findings through the
same `Severity`, `Region`, `Measurement`, `Finding`, `Report`, and `Progress`
types and inspects implicated parts through the same `Subject.PartsIn` query.

Constructors remain strict on mathematical invalidity. Design quality,
clearances, bend radii, seam flushness, and LOD budgets are evaluated through
composable `Criterion` checks grouped into a family `Suite`, allowing an agent
to assess, slice parts by problem `Region.Area`, refine, and confirm strict
improvement via `Report.Delta`.
