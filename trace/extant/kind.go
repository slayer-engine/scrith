package extant

type Kind uint8

const (
	Ray3D Kind = iota
	Voxel
	Sextants
)

// World reports whether the kind is a way of drawing a world, ray3d or
// voxel, as opposed to a way of viewing the picture.
func (kind Kind) World() bool {
	return kind == Ray3D || kind == Voxel
}

// View reports whether the kind is a way of viewing the picture, the
// sextants, as opposed to a way of drawing a world.
func (kind Kind) View() bool {
	return kind == Sextants
}
