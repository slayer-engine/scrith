package materials

// The yard's six substances, by name: what each is made of, as a
// formula. Steel has a density and an estimated optics besides. For the
// other five none is cited, so their Density is an error and their
// optics are never made: the yard's looks are painted, and paint covers
// whatever it meets. Each composition is an authored choice, said so
// below, not a citation.

// yard are the pages of the yard's six substances, by name.
var yard = map[string]page{
	// a plain carbon steel, iron with a little carbon in it, about a
	// fifth of a percent by share, an authored choice: no grade is
	// named for it. Its density is AISI 1020's, the grade with that much
	// carbon. Its optics are an estimate, the one steel-4340 has.
	"steel": {parts: map[string]float64{"Fe": 0.998, "C": 0.002},
		bulk: &bulkRow{7.87, "AZoM AISI 1020 low carbon steel datasheet, read 2026-12-28",
			"AISI 1020 low carbon steel", "https://www.azom.com/article.aspx?ArticleID=6114",
			"Density 7.87 g/cc"},
		proxy: &reflectancePage{
			release:  "Nominal visible reflectance estimate, 2026-12-28",
			material: "machined plain carbon steel appearance proxy (not a certified sample)",
			paper:    "Johnson and Christy 1974 transition-metal Fe reference range proxy",
			rows: []reflectanceRow{
				{Red, 610, .57, "estimated machined carbon steel normal reflectance at 610 nm"},
				{Green, 550, .55, "estimated machined carbon steel normal reflectance at 550 nm"},
				{Blue, 465, .52, "estimated machined carbon steel normal reflectance at 465 nm"},
			},
		}},
	// ferric oxide, Fe2O3, an authored choice for the yard's pigment
	// red: no source is cited for the formula and none for what it
	// would measure
	"ochre": {parts: map[string]float64{"Fe": 2, "O": 3}},
	// titanium dioxide, TiO2, an authored choice for the yard's white
	// coat
	"white": {parts: map[string]float64{"Ti": 1, "O": 2}},
	// cellulose, C6H10O5, an authored choice for the yard's boards: no
	// species is named and no analysis cited
	"timber": {parts: map[string]float64{"C": 6, "H": 10, "O": 5}},
	// polyisoprene, C5H8, an authored choice for the yard's rubber: the
	// isoprene unit, with no citation of the real compound or its
	// carbon black
	"tyre": {parts: map[string]float64{"C": 5, "H": 8}},
	// silica, SiO2, an authored choice for the yard's opaque glass,
	// which is not the silica an optical table would carry
	"window": {parts: map[string]float64{"Si": 1, "O": 2}},
}
