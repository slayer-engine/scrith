package waypoints

import "fmt"

// Name is the word transfer.
func (Transfer) Name() string { return transferName }

// Leg is ErrUnbuilt, saying which two bodies were asked: the one the
// plan starts on and the one its waypoint is on. A frame that hangs on no
// body is named by its own name.
func (Transfer) Leg(plan Plan) (Leg, error) {
	return nil, fmt.Errorf(unbuiltWords, ErrUnbuilt, "a transfer from",
		fmt.Sprintf("%s to %s", named(plan.In), named(plan.To.In)))
}

// Name is the word assist.
func (Assist) Name() string { return assistName }

// Leg is ErrUnbuilt, saying which body was asked, or that there is none.
func (regime Assist) Leg(plan Plan) (Leg, error) {
	which := noBodyName
	if regime.By != nil {
		which = regime.By.Name()
	}
	return nil, fmt.Errorf(unbuiltWords, ErrUnbuilt, "an assist by", which)
}
