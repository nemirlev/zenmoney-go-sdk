package client

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRetryDelay(t *testing.T) {
	// Exercise both endpoints of the random draw without relying on a seed.
	first := func(time.Duration) time.Duration { return 0 }
	last := func(n time.Duration) time.Duration { return n - 1 }
	policy := RetryPolicy{Exponential: true, WaitTime: 5, MaxWaitTime: 23}
	for retry, ceiling := range []time.Duration{5, 10, 20, 23, 23} {
		require.Equal(t, ceiling, policy.delay(retry, first))
		require.Equal(t, (ceiling+1)/2, policy.delay(retry, last))
	}
	policy.WaitTime = 1
	policy.MaxWaitTime = math.MaxInt64
	require.Equal(t, time.Duration(1<<62), policy.delay(62, first))
	require.Equal(t, time.Duration(math.MaxInt64), policy.delay(63, first))
	require.Equal(t, time.Duration(1<<62), policy.delay(math.MaxInt, last))

	fixed := RetryPolicy{WaitTime: time.Second}
	require.Equal(t, time.Second, fixed.delay(100, nil))
}
