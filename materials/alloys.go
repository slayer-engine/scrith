package materials

// reflectancePage is an appearance proxy with an explicit experimental basis.
// Its normal reflectances become effective, nonunique conductor indices.
type reflectancePage struct {
	release, material, paper string
	rows                     []reflectanceRow
}

type reflectanceRow struct {
	band                    Band
	wavelength, reflectance float64
	text                    string
}

// optics turns the page's rows into one reading for each band, each with
// its own source. It refuses a band outside red to blue and a band given
// twice.
func (leaf reflectancePage) optics() (Optics, error) {
	bands := make(map[Band]Reading, len(leaf.rows))
	for _, row := range leaf.rows {
		if row.band < Red || row.band > Blue {
			return Optics{}, refuse("unsupported reflectance band %s", row.band)
		}
		if _, duplicate := bands[row.band]; duplicate {
			return Optics{}, refuse("two reflectance estimates for %s", row.band)
		}
		source, err := newSource(leaf.release, leaf.material, leaf.paper, row.text)
		if err != nil {
			return Optics{}, err
		}
		read, err := conductorFromReflectance(row.wavelength, row.reflectance, source)
		if err != nil {
			return Optics{}, err
		}
		bands[row.band] = read
	}
	return newOptics(bands)
}

// bulkRow is a cited density independent of any radiation coefficient table.
// A density does not imply that attenuation coefficients are available.
type bulkRow struct {
	density                        float64
	release, material, paper, text string
}

// attach gives a material the row's density, with the row's citation as
// the density's source.
func (row bulkRow) attach(kind Material) (Material, error) {
	source, err := newSource(row.release, row.material, row.paper, row.text)
	if err != nil {
		return Material{}, err
	}
	return kind.atDensity(row.density, source)
}

// alloys use selected nominal compositions. They are not certified samples.
// Appearance proxies are separate from grade/composition and marked estimated.
var alloys = map[string]page{
	"nickel-aluminium-bronze": {
		// C95800 chosen mass shares, converted to atom-count proportions.
		parts: map[string]float64{
			"Cu": .815 / weights["Cu"], "Al": .09 / weights["Al"],
			"Ni": .045 / weights["Ni"], "Fe": .04 / weights["Fe"],
			"Mn": .01 / weights["Mn"],
		},
		bulk: &bulkRow{7.64, "Wieland Concast C95800 data, read 2026-11-17",
			"UNS C95800 at 20 degrees C", "https://www.concast.com/c95800.php",
			"Density 0.276 lb/in3 at 68 F; converted and rounded to 7.64 g/cm3"},
		proxy: &reflectancePage{
			release:  "Mullaney and Tatam 2025, Figure 6; two-significant-figure digitization",
			material: "as-deposited UNS C63280 sample K; C95800 appearance proxy",
			paper: "Emissivity Measurements of Metals Used in Wire-Arc-Directed " +
				"Energy Deposition Processes, doi:10.3390/met15101078",
			rows: []reflectanceRow{
				{Red, 610, .46, "610 nm: R approximately 0.46; digitization allowance +/-0.01"},
				{Green, 550, .40, "550 nm: R approximately 0.40; digitization allowance +/-0.01"},
				{Blue, 465, .27, "465 nm: R approximately 0.27; digitization allowance +/-0.01"},
			},
		},
	},
	"grey-cast-iron": {
		// ASTM A48 Class 30 nominal mass shares, converted to atom-count proportions.
		parts: map[string]float64{
			"Fe": .935 / weights["Fe"], "C": .0325 / weights["C"],
			"Si": .0225 / weights["Si"], "Mn": .0075 / weights["Mn"],
			"S": .0025 / weights["S"],
		},
		bulk: &bulkRow{7.15, "ASTM A48 grey iron datasheet summary, read 2026-12-19",
			"ASTM A48 Class 30 grey cast iron (nominal)", "https://www.pentictonfoundry.com/",
			"Typical density 7.15 g/cm3 (range 7.10-7.25 g/cm3)"},
		proxy: &reflectancePage{
			release:  "Nominal visible reflectance estimate, 2026-12-19",
			material: "machined grey cast iron appearance proxy (not a certified sample)",
			paper:    "Engineering metals visible reflectance survey (550 nm range 0.35-0.50 machined; 0.15-0.30 as-cast)",
			rows: []reflectanceRow{
				{Red, 610, .38, "estimated machined cast iron normal reflectance at 610 nm"},
				{Green, 550, .37, "estimated machined cast iron normal reflectance at 550 nm"},
				{Blue, 465, .36, "estimated machined cast iron normal reflectance at 465 nm"},
			},
		},
	},
	"steel-4340": {
		// AISI 4340 / UNS G43400 nominal midpoint mass shares.
		parts: map[string]float64{
			"Fe": .9582 / weights["Fe"], "Ni": .0182 / weights["Ni"],
			"Cr": .0080 / weights["Cr"], "Mn": .0070 / weights["Mn"],
			"C": .0040 / weights["C"], "Mo": .0025 / weights["Mo"],
			"Si": .0021 / weights["Si"],
		},
		bulk: &bulkRow{7.85, "AZoM AISI 4340 alloy steel datasheet, read 2026-12-19",
			"AISI 4340 (UNS G43400)", "https://www.azom.com/article.aspx?ArticleID=6772",
			"Density 7.85 g/cm3 (0.284 lb/in3)"},
		proxy: &reflectancePage{
			release:  "Nominal visible reflectance estimate, 2026-12-19",
			material: "machined low-alloy steel appearance proxy (not a certified sample)",
			paper:    "Johnson and Christy 1974 transition-metal Fe reference range proxy",
			rows: []reflectanceRow{
				{Red, 610, .57, "estimated machined alloy steel normal reflectance at 610 nm"},
				{Green, 550, .55, "estimated machined alloy steel normal reflectance at 550 nm"},
				{Blue, 465, .52, "estimated machined alloy steel normal reflectance at 465 nm"},
			},
		},
	},
	"stainless-304": {
		// AISI 304 / UNS S30400 nominal midpoint mass shares.
		parts: map[string]float64{
			"Fe": .700 / weights["Fe"], "Cr": .190 / weights["Cr"],
			"Ni": .0925 / weights["Ni"], "Mn": .010 / weights["Mn"],
			"Si": .0070 / weights["Si"], "C": .0005 / weights["C"],
		},
		bulk: &bulkRow{7.93, "AZoM AISI 304 stainless steel datasheet, read 2026-12-19",
			"AISI 304 (UNS S30400)", "https://www.azom.com/article.aspx?ArticleID=965",
			"Typical density 7.93 g/cm3 (range 7.90-8.00 g/cm3)"},
		proxy: &reflectancePage{
			release:  "Nominal visible reflectance estimate, 2026-12-19",
			material: "polished/fine-machined 304 stainless appearance proxy",
			paper:    "Engineering metals visible reflectance survey (550 nm range 0.50-0.65 polished)",
			rows: []reflectanceRow{
				{Red, 610, .61, "estimated 304 stainless normal reflectance at 610 nm"},
				{Green, 550, .58, "estimated 304 stainless normal reflectance at 550 nm"},
				{Blue, 465, .54, "estimated 304 stainless normal reflectance at 465 nm"},
			},
		},
	},
	"aluminium-6061": {
		// 6061-T6 wrought aluminium nominal midpoint mass shares.
		parts: map[string]float64{
			"Al": .975 / weights["Al"], "Mg": .010 / weights["Mg"],
			"Si": .006 / weights["Si"], "Cu": .0028 / weights["Cu"],
			"Fe": .0035 / weights["Fe"], "Cr": .0019 / weights["Cr"],
			"Zn": .0008 / weights["Zn"],
		},
		bulk: &bulkRow{2.70, "6061-T6 alloy specification summary, read 2026-12-19",
			"Aluminium 6061-T6", "https://www.americansteelandaluminum.com/",
			"Density 2.70 g/cm3"},
		proxy: &reflectancePage{
			release:  "Nominal visible reflectance estimate, 2026-12-19",
			material: "as-machined 6061-T6 aluminium appearance proxy",
			paper:    "Engineering metals visible reflectance survey (550 nm range 0.60-0.75 machined; 0.85-0.92 polished)",
			rows: []reflectanceRow{
				{Red, 610, .74, "estimated machined 6061 normal reflectance at 610 nm"},
				{Green, 550, .73, "estimated machined 6061 normal reflectance at 550 nm"},
				{Blue, 465, .71, "estimated machined 6061 normal reflectance at 465 nm"},
			},
		},
	},
	"aluminium-a356": {
		// A356 cast aluminium nominal midpoint mass shares.
		parts: map[string]float64{
			"Al": .922 / weights["Al"], "Si": .070 / weights["Si"],
			"Mg": .0035 / weights["Mg"], "Fe": .0015 / weights["Fe"],
			"Cu": .0015 / weights["Cu"], "Ti": .0015 / weights["Ti"],
		},
		bulk: &bulkRow{2.68, "A356 cast aluminium datasheet summary, read 2026-12-19",
			"Aluminium A356", "https://www.metalexchange.com/",
			"Typical density 2.68 g/cm3 (range 2.68-2.69 g/cm3)"},
		proxy: &reflectancePage{
			release:  "Nominal visible reflectance estimate, 2026-12-19",
			material: "sand-cast A356 aluminium appearance proxy",
			paper:    "Nominal diffuse/cast aluminium reflectance estimate below wrought 6061",
			rows: []reflectanceRow{
				{Red, 610, .58, "estimated cast A356 normal reflectance at 610 nm"},
				{Green, 550, .57, "estimated cast A356 normal reflectance at 550 nm"},
				{Blue, 465, .55, "estimated cast A356 normal reflectance at 465 nm"},
			},
		},
	},
	"brass-c36000": {
		// C36000 free-cutting brass nominal midpoint mass shares.
		parts: map[string]float64{
			"Cu": .615 / weights["Cu"], "Zn": .352 / weights["Zn"],
			"Pb": .031 / weights["Pb"], "Fe": .002 / weights["Fe"],
		},
		bulk: &bulkRow{8.49, "CDA C36000 datasheet summary, read 2026-12-19",
			"UNS C36000 free-cutting brass", "https://www.copper.org/",
			"Density 8.49 g/cm3 (range 8.49-8.50 g/cm3)"},
		proxy: &reflectancePage{
			release:  "Nominal visible reflectance estimate, 2026-12-19",
			material: "polished C36000 brass appearance proxy",
			paper:    "Engineering metals visible reflectance survey (550 nm range 0.55-0.70 polished)",
			rows: []reflectanceRow{
				{Red, 610, .79, "estimated polished brass normal reflectance at 610 nm"},
				{Green, 550, .63, "estimated polished brass normal reflectance at 550 nm"},
				{Blue, 465, .31, "estimated polished brass normal reflectance at 465 nm"},
			},
		},
	},
	"inconel-718": {
		// UNS N07718 nominal midpoint mass shares.
		parts: map[string]float64{
			"Ni": .525 / weights["Ni"], "Cr": .190 / weights["Cr"],
			"Fe": .185 / weights["Fe"], "Nb": .051 / weights["Nb"],
			"Mo": .0305 / weights["Mo"], "Ti": .009 / weights["Ti"],
			"Al": .005 / weights["Al"], "Mn": .002 / weights["Mn"],
			"Si": .002 / weights["Si"], "C": .0005 / weights["C"],
		},
		bulk: &bulkRow{8.19, "AZoM Inconel 718 datasheet, read 2026-12-19",
			"Inconel 718 (UNS N07718)", "https://www.azom.com/",
			"Typical density 8.19 g/cm3 (range 8.19-8.22 g/cm3)"},
		proxy: &reflectancePage{
			release:  "Nominal visible reflectance estimate, 2026-12-19",
			material: "clean/polished Inconel 718 appearance proxy",
			paper:    "Engineering metals visible reflectance survey (550 nm range 0.30-0.45 polished)",
			rows: []reflectanceRow{
				{Red, 610, .43, "estimated Inconel 718 normal reflectance at 610 nm"},
				{Green, 550, .40, "estimated Inconel 718 normal reflectance at 550 nm"},
				{Blue, 465, .36, "estimated Inconel 718 normal reflectance at 465 nm"},
			},
		},
	},
}
