package helpers

import (
	"errors"
	"fmt"
	"net/http"
)

// SeatLimit is kept only for source compatibility with older tests. This build
// deliberately ignores it: there is no commercial seat cap.
var SeatLimit = ""

// MemberSeatLimit returns 0 (unlimited) regardless of any legacy build stamp.
func MemberSeatLimit() int { return 0 }

// SeatLimitError remains a recognized error type for compatibility, but no
// production path creates it because member writes are not capped.
type SeatLimitError struct {
	Limit int
	Told  bool
}

func (e *SeatLimitError) Error() string {
	return fmt.Sprintf("This workspace has reached its configured member limit of %d.", e.Limit)
}

// IsSeatLimit reports whether err is (or wraps) a SeatLimitError.
func IsSeatLimit(err error) bool {
	var e *SeatLimitError
	return errors.As(err, &e)
}

// WriteSeatLimit answers a legacy SeatLimitError if one is ever supplied.
// Normal member operations never produce this error in this build.
func WriteSeatLimit(w http.ResponseWriter, err error) bool {
	var e *SeatLimitError
	if !errors.As(err, &e) {
		return false
	}
	WriteJSON(w, http.StatusForbidden, Envolope{
		"msg":    e.Error(),
		"status": "failed",
		"code":   "seat_limit",
		"limit":  e.Limit,
	})
	return true
}
