package assess

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// AircraftBodySection is one longitudinal station on a fuselage body loft.
type AircraftBodySection struct {
	Z, HalfWidth, Lo, Hi float64
}

// AircraftFoilSection is one spanwise station on a wing/fin/tailplane foil loft.
type AircraftFoilSection struct {
	X, Y, ZLE, Chord, Thickness float64
}

// AircraftPart describes one simplified vehicle YAML part for structural
// mating and silhouette assessment. It intentionally carries no manufactory
// import so scrith/assess stays at the bottom of the dependency stack.
type AircraftPart struct {
	Name         string
	Shape        string // "body", "foil", "duct", "duct-loft", "box", "rotor"
	At           [3]float64
	Size         [3]float64
	TurnZDeg     float64
	Mirror       bool
	Count        int
	BodySections []AircraftBodySection
	FoilSections []AircraftFoilSection
	LipInnerX    float64 // inner wall |x| at intake lip for duct-loft
	LipZ         float64
	HasLip       bool
}

// EvalAircraftMating runs generalized structural mating checks across an
// aircraft's simplified YAML parts and returns actionable findings suitable
// for both humans and local agents (such as Qwen).
func EvalAircraftMating(subject string, parts []AircraftPart) Report {
	var findings []Finding
	add := func(code string, sev Severity, msg string, measured, limit float64, unit string) {
		findings = append(findings, Finding{
			Code:        code,
			Severity:    sev,
			Region:      PointRegion(maths.Vec{}, 1.0),
			Message:     msg,
			Measurement: Measurement{Quantity: code, Unit: unit, Measured: measured, Limit: limit},
		})
	}

	var fus *AircraftPart
	var canopies []AircraftPart
	var nacelles []AircraftPart
	var splitters []AircraftPart
	for i := range parts {
		p := parts[i]
		if p.Shape == "body" && strings.Contains(p.Name, "fuselage") || strings.Contains(p.Name, "cabin") && p.Shape == "body" {
			if fus == nil || len(p.BodySections) > len(fus.BodySections) {
				cp := p
				fus = &cp
			}
		}
		if strings.Contains(p.Name, "canopy") && p.Shape == "body" {
			canopies = append(canopies, p)
		}
		if strings.Contains(p.Name, "splitter") || strings.Contains(p.Name, "diverter") {
			splitters = append(splitters, p)
		}
		if p.Shape == "duct" || p.Shape == "duct-loft" {
			if strings.Contains(p.Name, "engine") || strings.Contains(p.Name, "exhaust-case") || strings.Contains(p.Name, "nacelle") || strings.Contains(p.Name, "nozzle-fairing") {
				nacelles = append(nacelles, p)
			}
		}
	}

	fusHW := func(z float64) (float64, bool) {
		if fus == nil || len(fus.BodySections) < 2 {
			return 0, false
		}
		return interpBody(fus.BodySections, z, func(s AircraftBodySection) float64 { return s.HalfWidth }), true
	}
	fusHi := func(z float64) (float64, bool) {
		if fus == nil || len(fus.BodySections) < 2 {
			return 0, false
		}
		return interpBody(fus.BodySections, z, func(s AircraftBodySection) float64 { return s.Hi }), true
	}
	fusLo := func(z float64) (float64, bool) {
		if fus == nil || len(fus.BodySections) < 2 {
			return 0, false
		}
		return interpBody(fus.BodySections, z, func(s AircraftBodySection) float64 { return s.Lo }), true
	}

	// 1. canopy-crown-seal: front/rear canopy upper edge stays proud of spine.
	for _, c := range canopies {
		if len(c.BodySections) < 2 {
			continue
		}
		first := c.BodySections[0]
		last := c.BodySections[len(c.BodySections)-1]
		for _, st := range []struct {
			lbl string
			sec AircraftBodySection
		}{{"front", first}, {"rear", last}} {
			if hi, ok := fusHi(st.sec.Z); ok && st.sec.Hi < hi+0.02 {
				gap := hi - st.sec.Hi
				add("airframe.canopy-crown-seal", SeverityViolation,
					fmt.Sprintf("%s %s c_hi=%.3f is submerged below fuselage crown f_hi=%.3f at z=%.2f; raise hi to >= %.3f",
						c.Name, st.lbl, st.sec.Hi, hi, st.sec.Z, hi+0.04),
					gap, -0.02, "m")
			}
		}
	}

	// 2. canopy-continuity: no unbridged gap between split canopy pods.
	if len(canopies) > 1 {
		sort.Slice(canopies, func(i, j int) bool {
			return canopies[i].BodySections[0].Z < canopies[j].BodySections[0].Z
		})
		for i := 0; i+1 < len(canopies); i++ {
			a := canopies[i].BodySections[len(canopies[i].BodySections)-1].Z
			b := canopies[i+1].BodySections[0].Z
			if gap := b - a; gap > 0.01 {
				add("airframe.canopy-continuity", SeverityViolation,
					fmt.Sprintf("longitudinal gap of %.3f m between %s (z_max=%.2f) and %s (z_min=%.2f); close gap or add canopy bow frame",
						gap, canopies[i].Name, a, canopies[i+1].Name, b),
					gap, 0.01, "m")
			}
		}
	}

	// 3. pitot-embed: nose pitot boom must embed >= 0.05 m into nose tip.
	if fus != nil && len(fus.BodySections) >= 2 {
		noseZ := fus.BodySections[0].Z
		for _, p := range parts {
			if !strings.Contains(p.Name, "pitot") {
				continue
			}
			zAft := p.At[2] + p.Size[2]*0.5
			embed := zAft - noseZ
			if embed < 0.0 {
				add("airframe.pitot-embed", SeverityViolation,
					fmt.Sprintf("%s floats %.3f m ahead of nose z=%.2f; shift at[2] aft by %.3f m",
						p.Name, -embed, noseZ, -embed+0.06),
					embed, 0.05, "m")
			} else if embed < 0.05 {
				add("airframe.pitot-embed", SeverityWarning,
					fmt.Sprintf("%s embeds only %.3f m into nose z=%.2f; shift at[2] aft for >= 0.05 m embed",
						p.Name, embed, noseZ),
					embed, 0.05, "m")
			}
		}
	}

	// 4. no-exposed-intake-duct-ring: reject fixed-wing intake duct with count > 0.
	isRotorcraft := false
	for _, p := range parts {
		if strings.Contains(p.Name, "main-mast") || strings.Contains(p.Name, "main-rotor") {
			isRotorcraft = true
			break
		}
	}
	for _, p := range parts {
		if !isRotorcraft && p.Shape == "duct" && p.Count > 0 && strings.Contains(p.Name, "intake") {
			add("airframe.no-exposed-intake-duct-ring", SeverityViolation,
				fmt.Sprintf("%s uses shape: duct with count=%d (renders protruding fan ring); convert to shape: duct-loft or set count: 0",
					p.Name, p.Count),
				float64(p.Count), 0, "blades")
		}
	}

	// 5. intake-fuselage-join: intake lip must touch fuselage or splitter plate.
	for _, p := range parts {
		if p.Shape != "duct-loft" || !p.HasLip || !strings.Contains(p.Name, "intake") {
			continue
		}
		if hw, ok := fusHW(p.LipZ); ok && p.LipInnerX > hw-0.02 {
			bridged := false
			for _, sp := range splitters {
				spMin := math.Abs(sp.At[0]) - sp.Size[0]*0.5
				spMax := math.Abs(sp.At[0]) + sp.Size[0]*0.5
				if spMin <= hw+0.02 && spMax >= p.LipInnerX-0.02 {
					bridged = true
					break
				}
			}
			if !bridged {
				gap := p.LipInnerX - hw
				add("airframe.intake-fuselage-join", SeverityViolation,
					fmt.Sprintf("%s inner lip x=%.3f detaches from fuselage hw=%.3f by %.3f m; move at[0] inward or add a splitter plate",
						p.Name, p.LipInnerX, hw, gap),
					gap, -0.02, "m")
			}
		}
	}

	// 6. fin-deck-seat: vertical fins must embed vertically into a host deck/nacelle/fuselage.
	for _, p := range parts {
		if p.Shape != "foil" || math.Abs(p.TurnZDeg) <= 45 || len(p.FoilSections) == 0 {
			continue
		}
		rootX := math.Abs(p.At[0])
		rootY := p.At[1]
		zMid := p.FoilSections[0].ZLE + p.FoilSections[0].Chord*0.5
		if strings.Contains(p.Name, "ventral") {
			continue
		}
		bestTop := -1e9
		hostName := ""
		if hi, ok := fusHi(zMid); ok {
			if hw, ok2 := fusHW(zMid); ok2 && rootX <= hw+0.02 {
				bestTop = hi
				hostName = "fuselage"
			}
		}
		for _, n := range nacelles {
			nTop := n.At[1] + n.Size[1]*0.5
			nMinX := math.Abs(n.At[0]) - n.Size[0]*0.5
			nMaxX := math.Abs(n.At[0]) + n.Size[0]*0.5
			if rootX >= nMinX-0.02 && rootX <= nMaxX+0.02 && nTop > bestTop {
				bestTop = nTop
				hostName = n.Name
			}
		}
		if hostName != "" && rootY > bestTop-0.02 {
			add("airframe.fin-deck-seat", SeverityViolation,
				fmt.Sprintf("%s root y=%.3f floats above %s top y=%.3f; lower at[1] to <= %.3f",
					p.Name, rootY, hostName, bestTop, bestTop-0.04),
				rootY-bestTop, -0.02, "m")
		}
	}

	// 7. gear-crosstube-attach: rotorcraft skid crosstubes must embed into cabin belly.
	for _, p := range parts {
		if !strings.Contains(p.Name, "crosstube") {
			continue
		}
		if lo, ok := fusLo(p.At[2]); ok {
			top := p.At[1] + p.Size[1]*0.5
			if top < lo+0.02 {
				add("airframe.gear-crosstube-attach", SeverityViolation,
					fmt.Sprintf("%s top y=%.3f sits below cabin belly lo=%.3f; raise by %.3f m",
						p.Name, top, lo, lo+0.04-top),
					lo-top, -0.02, "m")
			}
		}
	}

	// 8. pitot-length-cap: keep nose pitot boom <= 4.5% of fuselage length so it
	// does not read as an oversized needle spike.
	if fus != nil && len(fus.BodySections) >= 2 {
		fusLen := fus.BodySections[len(fus.BodySections)-1].Z - fus.BodySections[0].Z
		if fusLen > 1.0 {
			maxPitot := 0.045 * fusLen
			for _, p := range parts {
				if !strings.Contains(p.Name, "pitot") {
					continue
				}
				if p.Size[2] > maxPitot {
					add("airframe.pitot-length-cap", SeverityWarning,
						fmt.Sprintf("%s length %.2f m exceeds 4.5%% of fuselage length (%.2f m); trim to <= %.2f m",
							p.Name, p.Size[2], fusLen, maxPitot),
						p.Size[2], maxPitot, "m")
				}
			}
		}
	}

	// 9. fin-tip-box-clear: boxy pods perched on swept fin tips break the
	// silhouette unless explicitly modeled as conformal antennas.
	for _, p := range parts {
		if p.Shape == "box" && strings.Contains(p.Name, "fin-pod") {
			add("airframe.fin-tip-box-clear", SeverityWarning,
				fmt.Sprintf("%s renders as a bolted-on box at the fin tip; blend into the fin loft or remove", p.Name),
				p.Size[1], 0, "m")
		}
	}

	// 10. canopy-protrusion-ratio: flag canopies protruding > 2.2% of fuselage
	// length above the local dorsal spine (catches fighter bubbles on flush bombers/SSTs).
	if fus != nil && len(fus.BodySections) >= 2 {
		fusLen := fus.BodySections[len(fus.BodySections)-1].Z - fus.BodySections[0].Z
		if fusLen > 10.0 {
			maxRatio := 0.022
			for _, c := range canopies {
				maxRise := 0.0
				peakZ := 0.0
				for _, sec := range c.BodySections {
					if hi, ok := fusHi(sec.Z); ok {
						if rise := sec.Hi - hi; rise > maxRise {
							maxRise = rise
							peakZ = sec.Z
						}
					}
				}
				if ratio := maxRise / fusLen; ratio > maxRatio {
					add("airframe.canopy-protrusion-ratio", SeverityWarning,
						fmt.Sprintf("%s protrudes %.2f m (%.1f%% of fuselage length) above spine at z=%.2f; check flush vs bubble class",
							c.Name, maxRise, ratio*100, peakZ),
						ratio, maxRatio, "ratio")
				}
			}
		}
	}

	return NewReport("aircraft", subject, 1, findings)
}

// interpBody reads one measure of the fuselage at station z, by straight
// line between the two body sections either side of it. get picks the
// measure: half-width, top or bottom. Before the first section and past
// the last it holds the end value, and two sections at the same station
// give the earlier one. secs must be in ascending Z and hold at least one
// section; the callers check for that.
func interpBody(secs []AircraftBodySection, z float64, get func(AircraftBodySection) float64) float64 {
	if z <= secs[0].Z {
		return get(secs[0])
	}
	if z >= secs[len(secs)-1].Z {
		return get(secs[len(secs)-1])
	}
	for i := 0; i+1 < len(secs); i++ {
		a, b := secs[i], secs[i+1]
		if z >= a.Z && z <= b.Z {
			d := b.Z - a.Z
			if d < 1e-9 {
				return get(a)
			}
			t := (z - a.Z) / d
			return get(a) + t*(get(b)-get(a))
		}
	}
	return get(secs[len(secs)-1])
}
