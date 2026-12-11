package mesh

// Shelf is where a mesh's grown trees are kept between runs. A mesh
// whose tree is kept is read from the shelf, not grown again.
//
// The key is a sha256 of the mesh's points and faces, as the tree is
// grown over them: 32 bytes, written out because mockgen cannot read
// sha256.Size in a type. treeKey's [sha256.Size]byte is passed to it as
// it is, so the compiler holds the two the same.
//
// The key does not name the program that grows the tree, so a shelf must
// fold its own program into the key: a tree is what this build grows,
// and another build may grow another.
//
// A shelf never decides a picture. A tree it cannot give, or gives
// wrong, is grown as if the shelf were not there.
type Shelf interface {
	// Look is the tree kept under a key: nil where none is kept, or an
	// error where the shelf could not say.
	Look(key [32]byte) ([]byte, error)
	// Store keeps a tree under a key, over any kept there before.
	Store(key [32]byte, packed []byte) error
}
