package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMemberSeatLimitIgnoresLegacyStamp(t *testing.T) {
	old := SeatLimit
	t.Cleanup(func() { SeatLimit = old })
	for _, stamp := range []string{"", "25", "1", "-1", "unlimited"} {
		SeatLimit = stamp
		if got := MemberSeatLimit(); got != 0 {
			t.Errorf("SeatLimit=%q produced limit %d, want 0 (unlimited)", stamp, got)
		}
	}
}

func TestSeatLimitError(t *testing.T) {
	err := fmt.Errorf("creating user: %w", &SeatLimitError{Limit: 25})
	if !IsSeatLimit(err) {
		t.Fatal("a wrapped seat limit must still be recognised")
	}
	if IsSeatLimit(fmt.Errorf("other")) {
		t.Fatal("other errors are not seat limits")
	}
	msg := (&SeatLimitError{Limit: 25}).Error()
	if msg != "This workspace has reached its configured member limit of 25." {
		t.Fatalf("message = %q", msg)
	}
}

// The refusal carries the limit as a number, so a member who meets it is
// told the plan's own figure ("Ask an admin to remove the 25-person limit")
// without reading the seats, which are an admin's.
func TestSeatLimitAnswerCarriesTheLimit(t *testing.T) {
	w := httptest.NewRecorder()
	if !WriteSeatLimit(w, fmt.Errorf("joining: %w", &SeatLimitError{Limit: 25})) {
		t.Fatal("a seat limit must be answered")
	}
	var body struct {
		Code  string `json:"code"`
		Limit int    `json:"limit"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusForbidden || body.Code != "seat_limit" || body.Limit != 25 {
		t.Fatalf("status %d, body %s", w.Code, w.Body.String())
	}
}

func TestSeatLimitErrorOnceTheAdminsAreTold(t *testing.T) {
	msg := (&SeatLimitError{Limit: 25, Told: true}).Error()
	if msg != "This workspace has reached its configured member limit of 25." {
		t.Fatalf("told: %q", msg)
	}
}
