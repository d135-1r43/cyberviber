package session

import (
	"testing"
	"time"
)

func TestShouldKeepLatestPlanUsageAndDropResetWindows(t *testing.T) {
	// given
	now := time.Unix(1_000_000, 0)
	s := New(time.Minute, nil)
	five := Limit{Pct: 23, Reset: now.Add(time.Hour)}
	week := Limit{Pct: 41, Reset: now.Add(48 * time.Hour)}

	// when / then
	if !s.SetUsage(Usage{FiveHour: five, SevenDay: week}) {
		t.Fatal("first report must change the usage")
	}
	if s.SetUsage(Usage{FiveHour: five, SevenDay: week}) {
		t.Fatal("same report must not count as a change")
	}
	if !s.SetUsage(Usage{FiveHour: Limit{Pct: 30, Reset: five.Reset}}) {
		t.Fatal("new 5h value must change the usage")
	}
	if u := s.Usage(now); u.FiveHour.Pct != 30 || u.SevenDay.Pct != 41 {
		t.Fatalf("a missing window must keep its last value: %+v", u)
	}
	if u := s.Usage(now.Add(2 * time.Hour)); u.FiveHour != (Limit{}) || u.SevenDay.Pct != 41 {
		t.Fatalf("the 5h window must be gone after its reset: %+v", u)
	}
}
