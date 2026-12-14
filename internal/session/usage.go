package session

import "time"

// Limit is one plan usage window (5 hours or 7 days) from Claude Code's status line input.
type Limit struct {
	Pct   int       `json:"pct"`
	Reset time.Time `json:"reset"`
}

// Known reports whether the window was reported and has not reset yet.
func (l Limit) Known(now time.Time) bool { return !l.Reset.IsZero() && now.Before(l.Reset) }

// Usage is the account's plan usage. It is the same for every session, so the store keeps
// one copy: the latest report wins.
type Usage struct {
	FiveHour Limit `json:"five_hour,omitzero"`
	SevenDay Limit `json:"seven_day,omitzero"`
}

// SetUsage records the latest plan usage; windows missing from u keep their last value
// until they reset. It reports whether anything changed.
func (s *Store) SetUsage(u Usage) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.usage
	if !u.FiveHour.Reset.IsZero() {
		s.usage.FiveHour = u.FiveHour
	}
	if !u.SevenDay.Reset.IsZero() {
		s.usage.SevenDay = u.SevenDay
	}
	return s.usage != old
}

// Usage returns the plan usage, with windows that have reset by now cleared.
func (s *Store) Usage(now time.Time) Usage {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.usage
	if !u.FiveHour.Known(now) {
		u.FiveHour = Limit{}
	}
	if !u.SevenDay.Known(now) {
		u.SevenDay = Limit{}
	}
	return u
}
