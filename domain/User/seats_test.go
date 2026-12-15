package domain

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func withSeats(t *testing.T, used int, countErr error) {
	t.Helper()
	oldC := countActiveMembers
	t.Cleanup(func() { countActiveMembers = oldC })
	countActiveMembers = func(context.Context) (int, error) { return used, countErr }
}

func TestSeatUsageReportsUnlimited(t *testing.T) {
	ctx := context.Background()
	withSeats(t, 500, nil)
	used, limit, err := SeatUsage(ctx)
	if err != nil || used != 500 || limit != 0 {
		t.Fatalf("SeatUsage = %d, %d, %v; want 500, 0, nil", used, limit, err)
	}
	if err := EnsureSeatAvailable(ctx); err != nil {
		t.Fatalf("EnsureSeatAvailable refused: %v", err)
	}
}

func TestMemberWritesAndReactivationNeverMeetASeatCap(t *testing.T) {
	ctx := context.Background()
	withSeats(t, 500, nil)
	writes := 0
	if err := WithSeat(ctx, func(context.Context) error { writes++; return nil }); err != nil || writes != 1 {
		t.Fatalf("WithSeat: writes=%d err=%v", writes, err)
	}
	writes = 0
	if err := withSeatForReactivation(ctx, uuid.New(), func(context.Context) error { writes++; return nil }); err != nil || writes != 1 {
		t.Fatalf("withSeatForReactivation: writes=%d err=%v", writes, err)
	}
}
