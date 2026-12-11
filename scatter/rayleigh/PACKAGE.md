# scatter/rayleigh

rg search terms: Rayleigh, molecular scattering, cross section, Bodhaine,
phase function, Mean, refractive index, photon cosine

**What it is.** Implements Rayleigh scattering by gas molecules much smaller
than the wavelength: molecular cross-section from gas refractive index
(Bodhaine et al. 1999, eq. 23), the Rayleigh phase function (unit-sphere
normalized and mean-one scaled), and exact inverse-CDF cosine sampling.

**Where it sits.** Shared by atmospheric and gas scattering packages in
`scrith` and `slayer`. Imports only the Go standard library. Companion Metal
shaders cannot import Go code, so shader tests verify constants against this
package.

**Start reading at.** `rayleigh.go`.
