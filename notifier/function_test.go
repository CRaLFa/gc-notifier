package notifier

import (
	"testing"
	"time"
)

func TestIsOnBiweeklyCycle(t *testing.T) {
	base := time.Date(2026, 8, 4, 0, 0, 0, 0, jst)

	cases := []struct {
		day  time.Time
		want bool
	}{
		{time.Date(2026, 8, 4, 0, 5, 0, 0, jst), true},
		{time.Date(2026, 8, 11, 0, 5, 0, 0, jst), false},
		{time.Date(2026, 8, 18, 8, 15, 0, 0, jst), true},
		{time.Date(2026, 9, 1, 23, 59, 0, 0, jst), true},
		{time.Date(2026, 9, 29, 0, 5, 0, 0, jst), true},
		{time.Date(2026, 10, 20, 0, 5, 0, 0, jst), false},
		{time.Date(2026, 10, 27, 0, 5, 0, 0, jst), true},
		// 基準日より前 (負の日数) でも正しく判定できること
		{time.Date(2026, 7, 21, 0, 5, 0, 0, jst), true},
		{time.Date(2026, 7, 28, 0, 5, 0, 0, jst), false},
	}
	for _, c := range cases {
		if got := isOnBiweeklyCycle(base, c.day); got != c.want {
			t.Errorf("isOnBiweeklyCycle(%s) = %v, want %v", c.day.Format(time.DateOnly), got, c.want)
		}
	}
}
