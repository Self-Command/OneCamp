package helpers

import (
	"encoding/json"
	"testing"
)

func withSeatLimit(t *testing.T, v string) {
	t.Helper()
	old := SeatLimit
	SeatLimit = v
	t.Cleanup(func() { SeatLimit = old })
}

func TestNoCommercialPlanGate(t *testing.T) {
	withSeatLimit(t, "25")
	if MemberSeatLimit() != 0 {
		t.Fatalf("legacy stamp still limits seats: %d", MemberSeatLimit())
	}
	if OnFreePlan() {
		t.Fatal("this build must never report the free plan")
	}
	for _, f := range CompanyControls {
		if !PlanAllows(f) {
			t.Errorf("company control %s is still gated", f)
		}
	}
	if got := LockedFeatures(); len(got) != 0 {
		t.Errorf("locked = %v", got)
	}
}

func TestLockedFeaturesSerialisesAsAnEmptyList(t *testing.T) {
	b, _ := json.Marshal(LockedFeatures())
	if string(b) != "[]" {
		t.Errorf("locked = %s, want []", b)
	}
}
