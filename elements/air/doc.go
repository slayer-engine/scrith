// Package air models planetary air columns and plans light transport through
// them. Earth and Venus use embedded profiles. The measured solar spectrum
// enters through ReadSun.
//
// Named combines a planet's column and solar spectrum. NewPlan prepares the
// wavelength columns and the ground for skylight's solver. Plan.Solve returns
// fields that supply a sky, direct sunlight, and an incident exposure meter.
//
// Package air/sky models single scattering from an individual distant light.
// It uses a separate dry-air approximation for twilight and moonlit skies.
package air
