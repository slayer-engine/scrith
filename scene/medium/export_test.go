package medium

// Leak is the outside check of the bounds contract, for the tests of the
// package that stand outside it: a generated mock of Medium lives in
// mediummock, which imports this package, so a test that uses one cannot be
// inside it.
var Leak = leak
