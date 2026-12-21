package waypoints

// The air regime's name, as Name gives it.
const airName = "air"

// The numbers of flight that are picked, each by the waypoints work,
// 2026-12-15, and none measured.
const (
	// airRest is the speed over the ground, in metres a second, below
	// which a start is at rest: a tenth, slower than a person walks, so
	// that a vehicle that is only rounding off a halt is not turning.
	airRest = 0.1

	// onCourse is how near, in radians, a heading must be to the course
	// to the waypoint for the vehicle to be on it and to need no turn: a
	// billionth, six millimetres on the Earth's sphere, and far under
	// what the readings of a heading are good to.
	onCourse = 1e-9

	// airRounds is the most times a timed leg's path is worked out at
	// a speed to find the speed that flies it in its time. It is picked
	// so that a time within a ten thousandth of the soonest a turn allows,
	// which leaves nearly all of the error each round, is found: one
	// ten thousandth over takes about 800 rounds to agree to airWithin.
	airRounds = 1000

	// airWithin is how near, in metres a second, two speeds must be to
	// agree: a nanometre, below any speed that can be told.
	airWithin = 1e-9

	// belowSea is how far, in metres, below the sea a place may be and
	// still be taken as at it: a centimetre, ten times what frame.Geodesy
	// is good to for a height, so that a place on the sea is not out of
	// the standard air for a rounding.
	belowSea = 0.01

	// levelWithin is how small a rise, in metres, may be and be none: a
	// millimetre, what a height read through frame.Geodesy is good to, so
	// that a vehicle flying level is not climbed for an instant by the
	// rounding of the height it reached.
	levelWithin = 0.001
)

// The numbers of air that are defined.
const (
	// freedoms is the degrees of freedom of a molecule of an ideal
	// diatomic gas: three of moving and two of turning. Defined.
	freedoms = 5.0

	// airGamma is the ratio of the specific heats of air, taken as that
	// of an ideal diatomic gas: the degrees of freedom plus two over the
	// degrees of freedom, seven fifths, 1.4. Defined by kinetic theory.
	airGamma = (freedoms + two) / freedoms

	// smoothTwo and smoothThree are the 2 and the 3 of the smooth step
	// that eases the roll: x squared times three less two x. Defined.
	smoothTwo   = 2.0
	smoothThree = 3.0

	// half is one half. Defined: the share of a turn that the roll's
	// easing is shortened to when the turn is shorter than two of airRoll.
	half = 0.5

	// airBankLimit is the bank at and past which no turn can be
	// worked out: a quarter turn, whose tangent is not a number above
	// nought. Defined.
	airBankLimit = quarterTurn
)

// The words of the air regime's refusals and of a meeting's, each said
// by refusal or by Plan's refuse, after the regime's name, the leg's
// number and the waypoint's name where they have them.
const (
	// noGMWords says the body has no gravitational parameter.
	noGMWords = "%s leg %d to waypoint %q: the body %q has no GM, and no " +
		"surface gravity to bank against"

	// bankWords says the bank is a quarter turn or more.
	bankWords = "%s leg %d to waypoint %q: the bank %g is a quarter turn " +
		"or more"

	// circleWords says no turn of the radius reaches the waypoint.
	circleWords = "%s leg %d to waypoint %q: a turn of radius %.0f " +
		"metres " +
		"cannot reach it, %.0f metres away, either way round"

	// noSpeedWords says no speed flies a timed leg's path in its time.
	noSpeedWords = "%s leg %d to waypoint %q: no speed flies the path in " +
		"the time asked, %v: the last speed tried, %g metres a " +
		"second, " +
		"needs %g"

	// trialWords says a trial speed's turn of a timed leg cannot reach.
	trialWords = "%s leg %d to waypoint %q: no speed flies the path in " +
		"the time asked, %v: at %g metres a second a turn of radius " +
		"%.0f metres cannot reach it"

	// moverFrameWords says a mover gave no frame.
	moverFrameWords = "waypoint %q: its mover gives no frame at %v"

	// moverPlaceWords says a mover gave a place that is not finite.
	moverPlaceWords = "waypoint %q: its mover gives the place %v at %v, " +
		"which is not finite"

	// moverCarryWords says a mover's two places cannot be compared.
	moverCarryWords = "waypoint %q: its mover's places at %v, in %q and " +
		"%q, cannot be compared: %w"
)
