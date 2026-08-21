package fundinglookup

import "errors"

type Coordinator struct{ policy ErrorPolicy }

func NewCoordinator() *Coordinator {
	return &Coordinator{policy: ErrorPolicy{Compatibility: "v1", Prefix: "funding lookup"}}
}

func (c *Coordinator) Classify(err error) string {
	err = c.policy.Normalize(err)
	if err == nil {
		return "ok"
	}
	if errors.Is(err, ErrBusinessUnavailable) {
		return "service_unavailable"
	}
	return "internal_error"
}
