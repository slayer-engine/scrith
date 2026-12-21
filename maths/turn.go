package maths

import "math"

// half is one half. Defined: one over two.
const half = 0.5

// sameWithin is how near, in radians, two orientations must be to be
// taken as the same: a millionth of a millionth of a radian. It is
// picked by the waypoints work, 2026-12-15. The arrows of an orientation
// made from a sine and a cosine are unit and square only to a few units
// in the last place, so the turn between an orientation and itself reads
// as some 1e-16, and 1e-12 is ten thousand times that.
//
//ninja:vow source picked by hand and not derived; maths reads no file
const sameWithin = 1e-12

// halfWithin is how small the sine of a turn must be for it to be taken
// as a half turn, whose axis has two equal answers: a thousandth of a
// millionth. It is picked by the waypoints work, 2026-12-15. The sine
// of a half turn made in floats is about 1e-16, and 1e-9 is ten million
// times that, while a turn 1e-9 short of a half has the axis its sine
// gives, to about 1e-7.
//
//ninja:vow source picked by hand and not derived; maths reads no file
const halfWithin = 1e-9

// partNought is how small a part of an axis must be to count as nought
// in the half turn's rule that the first part not nought is above
// nought: a thousandth of a millionth. It is picked by the waypoints
// work, 2026-12-15. A part that is nought in truth comes out of the
// working as some 1e-16, so 1e-9 passes it by, and no axis a person
// writes has a part that small and not nought.
//
//ninja:vow source picked by hand and not derived; maths reads no file
const partNought = 1e-9

// Apart is the one turn that carries this orientation onto another:
// the axis it is about, a unit direction in the parent's space, and
// the angle, in radians from nought to pi. Two orientations that are
// the same are apart by nought about the x axis. Two that are half a
// turn apart have two such axes, and the one given is the one whose
// first part that is not nought is above nought.
//
// Orientations apart by less than a millionth of a millionth of a
// radian are taken as the same, since the arrows of one made by a sine
// and a cosine are square only to the last places. A turn within a
// thousandth of a millionth of a half is taken as a half.
func (turn Orientation) Apart(other Orientation) (axis Vec, angle float64) {
	from, to := turn.axes(), other.axes()
	arrows := [dimensions][2]Vec{{from.X, to.X}, {from.Y, to.Y},
		{from.Z, to.Z}}
	// the turn carrying from onto to is the sum, over the three arrows,
	// of each arrow before laid onto the arrow after. Its sine times
	// its axis is half the sum of the crosses of each before with its
	// after, and its cosine is half what is left of the sum of the
	// dots when one is taken off.
	var spin Vec
	var trace float64
	for _, arrow := range arrows {
		spin = spin.Add(arrow[0].Cross(arrow[1]).Scale(half))
		trace += arrow[0].Dot(arrow[1])
	}
	cosine := (trace - unity) * half
	angle = math.Atan2(spin.Len(), cosine)
	if angle < sameWithin {
		return XAxis, nought
	}
	if cosine >= nought {
		return spin.Unit(), angle
	}
	return wideAxis(arrows, cosine, spin), angle
}

// wideAxis is the unit axis of a turn of more than a quarter, whose
// sine is too small beside its cosine to give the axis well. The turn's
// matrix, its symmetric part less its cosine times one, is one less the
// cosine times the axis laid against itself, the part that is the same
// either way round. A column of it is the axis scaled, and the column
// with the greatest diagonal is the best conditioned.
//
// The axis is turned about to agree with spin, the sine times the axis,
// unless that is too small to say, which is a half turn: then it is
// turned so that its first part that is not nought is above nought.
func wideAxis(arrows [dimensions][2]Vec, cosine float64, spin Vec) Vec {
	var square [dimensions][dimensions]float64
	for _, arrow := range arrows {
		after, before := parts(arrow[1]), parts(arrow[0])
		for row := range dimensions {
			for column := range dimensions {
				forward := after[row] * before[column]
				back := after[column] * before[row]
				square[row][column] += half * (forward + back)
			}
		}
	}
	best := nought
	for column := range dimensions {
		square[column][column] -= cosine
		if square[column][column] > square[best][best] {
			best = column
		}
	}
	axis := Vec{square[nought][best], square[unity][best],
		square[dimensions-unity][best]}.Unit()
	if spin.Len() > halfWithin {
		if axis.Dot(spin) < nought {
			return axis.Neg()
		}
		return axis
	}
	// the first part that is not nought gives the sign; the axis is a
	// unit one, so some part is not
	first := float64(nought)
	for _, part := range parts(axis) {
		if first == nought && math.Abs(part) > partNought {
			first = part
		}
	}
	if first < nought {
		return axis.Neg()
	}
	return axis
}

// parts is the three parts of a vector, x then y then z, as a list.
func parts(vec Vec) [dimensions]float64 {
	return [dimensions]float64{vec.X, vec.Y, vec.Z}
}

// Toward is this orientation turned a share of the way to another,
// the short way round, about the one axis Apart gives: nought is this
// orientation, one is the other, a half is half the angle. A share
// outside nought to one turns on past either end at the same rate.
// The result's axes are unit and square to one another.
func (turn Orientation) Toward(other Orientation, share float64) Orientation {
	axis, angle := turn.Apart(other)
	return Rotation(axis, share*angle).Then(turn)
}
