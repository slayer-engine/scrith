package assembly

import (
	"fmt"
	"math"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// offAxis is how far aside, in metres, and tipped, in radians, the offset of an exported
// cylinder may be and still count as along its axis.
const offAxis = 1e-8

// MountRef names a mount by the child it is on.
type MountRef struct {
	Child string
	Name  string
}

// ExportedMount publishes a child's mount as the assembly's own, and says what is
// expected there. Offset moves it in the child mount's frame.
type ExportedMount struct {
	Name      string
	Child     MountRef
	Offset    maths.Subspace
	Expected  Mount
	Tolerance Tolerance
}

// Mate says that two mounts meet, and how closely.
type Mate struct {
	Name      string
	A, B      MountRef
	Tolerance FrameTolerance
	// EngagementM selects a pin/bore mate. Zero selects a fixed frame mate.
	EngagementM float64
}

// Assembly is parts hung on mounts, placed in its parent's frame. It knows where
// they are and not what they are made of. A part is one with no children. Exports
// publish only selected immediate child mounts.
type Assembly struct {
	Name     string
	Frame    maths.Subspace
	Mounts   map[string]Mount
	Children []*Assembly
	Exported []ExportedMount
	Mates    []Mate
}

// resolvedMount is a mount and the seat it began as, however often exported.
type resolvedMount struct {
	Mount
	seat string
}

// CheckReference verifies the solved hierarchy, including its declared
// exports at the reference pose. Seat identity survives nested exports.
func CheckReference(root *Assembly) FitReport {
	var report FitReport
	walk(&report, root, "", map[*Assembly]bool{}, map[string]bool{})
	return report
}

// walk checks the assembly tree and resolves mounts in each node’s local namespace.
func walk(report *FitReport, node *Assembly, prefix string, active map[*Assembly]bool, claimed map[string]bool) map[string]resolvedMount {
	if node == nil || active[node] || !Rigid(node.Frame) || !validName(node.Name) {
		report.Issues = append(report.Issues, violation(prefix+"node", "invalid or cyclic instance"))
		return nil
	}
	active[node] = true
	defer delete(active, node)
	path := prefix + node.Name + "/"
	own := make(map[string]resolvedMount)
	for name, a := range node.Mounts {
		if !validName(name) || !a.valid() {
			report.Issues = append(report.Issues, violation(path+name, "invalid mount"))
			continue
		}
		own[name] = resolvedMount{a, path + name}
	}
	children := make(map[string]map[string]resolvedMount)
	for _, child := range node.Children {
		if child == nil {
			report.Issues = append(report.Issues, violation(path+"node", "missing child instance"))
			continue
		}
		if _, duplicate := children[child.Name]; duplicate {
			report.Issues = append(report.Issues, violation(path+"node", "missing or repeated child instance"))
			continue
		}
		children[child.Name] = walk(report, child, path, active, claimed)
	}
	for _, mate := range node.Mates {
		report.Issues = append(report.Issues, checkMate(path, mate, children, claimed))
	}
	for _, exp := range node.Exported {
		found := children[exp.Child.Child][exp.Child.Name]
		_, duplicate := own[exp.Name]
		a, i := exportMount(path, exp, found, duplicate)
		report.Issues = append(report.Issues, i)
		if i.Status == FitOK {
			own[exp.Name] = a
		}
	}
	for name, a := range own {
		a.Frame = a.Frame.Within(node.Frame)
		own[name] = a
	}
	return own
}

// validName requires a single nonempty assembly path component.
func validName(name string) bool { return name != "" && !strings.Contains(name, "/") }

// violation records a failed fit with its path and explanation.
func violation(name, message string) FitIssue {
	return FitIssue{Name: name, Status: FitViolation, Message: message}
}

// checkMate resolves both mount endpoints and tests their requested mating constraints.
func checkMate(path string, mate Mate, children map[string]map[string]resolvedMount, claimed map[string]bool) FitIssue {
	name := path + mate.Name
	a := children[mate.A.Child][mate.A.Name]
	b := children[mate.B.Child][mate.B.Name]
	if !validName(mate.Name) || a.seat == "" || b.seat == "" || a.seat == b.seat ||
		!mate.Tolerance.valid() || !finite(mate.EngagementM) || mate.EngagementM < 0 {
		return violation(name, "invalid mate or missing mount")
	}
	result := FitIssue{Name: name, Status: FitOK}
	if mate.EngagementM == 0 {
		if a.Cylinder != nil || b.Cylinder != nil {
			return violation(name, "cylindrical mates require an engagement limit")
		}
		result.compare("position-error", "m", a.Frame.Origin.Sub(b.Frame.Origin).Len(), mate.Tolerance.MaxPosErrM, false)
		result.compare("rotation-error", "rad", rotationAngle(a.Frame.Orientation, b.Frame.Orientation), mate.Tolerance.MaxAngleRad, false)
		return result
	}
	if a.Cylinder == nil || b.Cylinder == nil || a.Cylinder.Role == b.Cylinder.Role {
		return violation(name, "need a pin and a bore")
	}
	if claimed[a.seat] || claimed[b.seat] {
		return violation(name, "seat is already assigned")
	}
	claimed[a.seat], claimed[b.seat] = true, true
	if a.Cylinder.Role == Bore {
		a, b = b, a
	}
	cylinderFit(&result, a.Mount, b.Mount, mate.Tolerance, mate.EngagementM)
	return result
}

// exportMount publishes a resolved mount under a checked name and frame.
func exportMount(path string, exp ExportedMount, found resolvedMount, duplicate bool) (resolvedMount, FitIssue) {
	name := path + exp.Name
	t := exp.Tolerance
	if !validName(exp.Name) || duplicate || found.seat == "" || !exp.Expected.valid() ||
		!Rigid(exp.Offset) || !t.FrameTolerance.valid() ||
		!finite(t.RadiusTolM, t.SpanTolM) || t.RadiusTolM < 0 || t.SpanTolM < 0 {
		return found, violation(name, "invalid export or missing mount")
	}
	c, expected := found.Cylinder, exp.Expected.Cylinder
	if (c == nil) != (expected == nil) || (c != nil && c.Role != expected.Role) {
		return found, violation(name, "export interface does not match expected role")
	}
	found.Frame = exp.Offset.Within(found.Frame)
	result := FitIssue{Name: name, Status: FitOK}
	result.compare("position-error", "m", found.Frame.Origin.Sub(exp.Expected.Frame.Origin).Len(), t.MaxPosErrM, false)
	angle := rotationAngle(found.Frame.Orientation, exp.Expected.Frame.Orientation)
	if c != nil {
		aside := math.Hypot(exp.Offset.Origin.X, exp.Offset.Origin.Y)
		tipped := axisAngle(exp.Offset.Orientation.Out(maths.ZAxis), maths.ZAxis)
		if aside > offAxis || tipped > offAxis {
			return found, violation(name, fmt.Sprintf("cylindrical export offset must preserve "+
				"its axis: %.4g mm aside and %.4g rad tipped, at most %.4g mm and %.4g rad",
				aside*1000, tipped, offAxis*1000, offAxis))
		}
		shift := exp.Offset.Origin.Z
		copied := *c
		copied.SpanM = [2]float64{c.SpanM[0] - shift, c.SpanM[1] - shift}
		found.Cylinder = &copied
		result.compare("radius-error", "m", math.Abs(c.RadiusM-expected.RadiusM), t.RadiusTolM, false)
		spanError := max(math.Abs(copied.SpanM[0]-expected.SpanM[0]), math.Abs(copied.SpanM[1]-expected.SpanM[1]))
		result.compare("span-error", "m", spanError, t.SpanTolM, false)
		angle = axisAngle(found.Frame.Orientation.Out(maths.ZAxis), exp.Expected.Frame.Orientation.Out(maths.ZAxis))
	}
	result.compare("rotation-error", "rad", angle, t.MaxAngleRad, false)
	return found, result
}
