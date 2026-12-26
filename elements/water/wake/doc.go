// Package wake is the waves a body raises in the water it moves through, and
// the foam it leaves there.
//
// It is given the body's faces, as they stand in the water, and a speed.
// It finds what of the body is under the water's mean level, layer by
// layer, and from that alone the waves that go along with it. It knows no
// bow, no keel and no kind of craft: a hull, two hulls, a strut, a heeled
// hull that first meets the water half way along and a swimmer's back are
// one case, and nothing need be the same on both sides.
//
// The waves are the steady waves of linear theory (Kelvin, Michell,
// Havelock): every layer of the body pushes water aside as it comes, and
// the water's answer to each wave length is one division. The lengths of
// a yacht's waves run from a hand's breadth at the stem to the ship's own
// length, and the pattern trails for a mile, so it is worked out in three
// windows laid one in another, each four times as fine as the last.
//
// A body's frame is level and goes with it. X is ahead, the way it goes;
// Y is up from the water's mean level; Z is to starboard. All lengths are
// metres and all times seconds.
package wake
