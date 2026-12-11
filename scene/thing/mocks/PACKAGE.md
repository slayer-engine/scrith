# scene/thing/mocks

rg search terms: MockMotion, MockTexture, gomock, mockgen, thing mock,
generate.sh

**What it is.** A mock package, generated with go.uber.org/mock, holding
`MockMotion` for `thing.Motion` and `MockTexture` for `texture.Texture`.

**Where it sits.** Imported by the tests of `scene/thing` only. Leans on
`maths` only, so the thing tests may import it without a cycle. The texture
mock sits here because `scene/texture/mocks` has no mock of `Texture` yet;
it can move beside its interface when that package makes one. The shape
mock is `scene/shape/shapemock`'s.

**Start reading at.** `generate.sh` for how it is made; the other files are
generated.
