package fundinglookup_test

import (
	"carecontinuity/internal/continuity/fundinglookup"
	"errors"
	"testing"
)

func TestFundingPlanLookupPublicBehavior(t *testing.T) {
	coordinator := fundinglookup.NewCoordinator()
	if got := coordinator.Classify(fundinglookup.ErrBusinessUnavailable); got != "service_unavailable" {
		t.Fatalf("expected recognizable business error, got %q", got)
	}
	if got := coordinator.Classify(errors.New("storage connection failed")); got != "internal_error" {
		t.Fatalf("unknown error returned %q", got)
	}
	if got := coordinator.Classify(nil); got != "ok" {
		t.Fatalf("successful path returned %q", got)
	}
}
