package eventbus

import "testing"

func TestRetrySecondsUsesBoundedExponentialBackoff(t *testing.T) {
	cases := []struct{ attempt, want int }{
		{0, 2}, {1, 2}, {2, 4}, {3, 8}, {10, 1024}, {12, 1024},
	}
	for _, tc := range cases {
		if got := retrySeconds(tc.attempt); got != tc.want {
			t.Errorf("retrySeconds(%d) = %d, want %d", tc.attempt, got, tc.want)
		}
	}
}
