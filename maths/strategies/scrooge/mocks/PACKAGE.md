# maths/strategies/scrooge/mocks

rg search terms: mock node, MockNode, MockAsker, NewMockNode, NewMockAsker, gomock, mockgen, scrooge mock, stand-in node

**What it is.** A mock package: the generated go.uber.org/mock mocks of `scrooge.Node` and `scrooge.Asker` (`scrooge.go`), made by `generate.sh`. They are for tests of code that is handed a node or an asker: `node := mocks.NewMockNode(gomock.NewController(t))`, then `node.EXPECT().Aggregate().Return(made).AnyTimes()`. A test that uses them makes no scene and no set.

**Where it sits.** Beside the interfaces it mocks, in scrith. It imports scrooge and gomock, so a test that uses it is in package `scrooge_test`.

**Start reading at.** `generate.sh` for how the mocks are produced.

**Notes.** Generated; do not edit `scrooge.go` by hand. Regenerate by running `generate.sh` from the scrooge directory after either interface changes.
