# moonlight

Computes full-moon illumination at Earth from the Sun's modeled spectrum,
lunar geometric albedo, and lunar radius and distance. It can attenuate the
Moon's light along its path through air and light an image of the lunar disc.

General spectral conversion belongs to `spectrum`. Single-source atmospheric
scattering belongs to `elements/air/sky`. The old moonlight sky types and constructors
forward to that package for existing callers.
