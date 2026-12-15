package domain

// This build has no commercial seat limit: SeatUsage reports the current member
// count with limit 0 (unlimited), EnsureSeatAvailable always allows the next
// member, and member creation/reactivation run without a cap.

import (
	"context"

	"github.com/akashc777/OneCamp/models/pgexec"
	"github.com/google/uuid"
)

const activeMembersQuery = `SELECT count(*) FROM users
	WHERE deleted_at IS NULL AND is_bot = false AND is_external = false`

var countActiveMembers = queryActiveMembers

// SeatUsage is how many people the workspace has and how many its plan covers.
// The second value is always 0 (unlimited).
func SeatUsage(ctx context.Context) (used, limit int, err error) {
	used, err = countActiveMembers(ctx)
	return used, 0, err
}

// EnsureSeatAvailable always allows another member.
func EnsureSeatAvailable(context.Context) error { return nil }

// WithSeat runs add without a member cap.
func WithSeat(ctx context.Context, add func(context.Context) error) error {
	return add(ctx)
}

// withSeatForReactivation runs a reactivation without a member cap.
func withSeatForReactivation(ctx context.Context, _ uuid.UUID, update func(context.Context) error) error {
	return update(ctx)
}

func queryActiveMembers(ctx context.Context) (int, error) {
	return pgexec.Scalar[int](ctx, activeMembersQuery)
}
