package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculateProgress_MonthCardUsesStartsAtPlus30DaysAsMonthlyResetTime(t *testing.T) {
	svc := newTestSubscriptionService()
	startsAt := time.Date(2026, 6, 11, 15, 20, 32, 0, time.UTC)
	monthlyWindowStart := startsAt
	expiresAt := startsAt.AddDate(0, 0, 30)

	sub := &UserSubscription{
		ID:                 1,
		StartsAt:           startsAt,
		ExpiresAt:          expiresAt,
		MonthlyUsageUSD:    1190.0,
		MonthlyWindowStart: ptrTime(monthlyWindowStart),
	}
	group := &Group{
		Name:            "Monthly",
		MonthlyLimitUSD: ptrFloat64(1200.0),
	}

	progress := svc.calculateProgress(sub, group)

	require.NotNil(t, progress.Monthly)
	assert.Equal(t, expiresAt, progress.Monthly.ResetsAt, "30-day subscriptions should show monthly quota ending at expires_at")
}
