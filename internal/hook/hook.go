// Package hook implements `cyberviber hook`: read a Claude Code hook payload, enrich it, forward it.
package hook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/d135-1r43/cyberviber/internal/event"
	"github.com/d135-1r43/cyberviber/internal/mux"
	"github.com/d135-1r43/cyberviber/internal/proc"
	"github.com/d135-1r43/cyberviber/internal/session"
)

type payload struct {
	event.Event
	ToolInput       json.RawMessage `json:"tool_input"`
	ParentSessionID string          `json:"parent_session_id"`
}

// Build parses the hook payload from r and adds activity text and process information.
func Build(r io.Reader, getenv func(string) string, agent func() (proc.Proc, bool), now time.Time) (event.Event, error) {
	var p payload
	if err := json.NewDecoder(io.LimitReader(r, 16<<20)).Decode(&p); err != nil {
		return event.Event{}, fmt.Errorf("parse hook payload: %w", err)
	}
	if err := fromVibe(&p); err != nil {
		return event.Event{}, err
	}
	e := p.Event
	e.Time = now
	switch e.Name {
	case event.PreToolUse:
		e.Activity, e.File = event.Summarize(e.ToolName, p.ToolInput)
	case event.PermissionRequest:
		act, _ := event.Summarize(e.ToolName, p.ToolInput)
		e.Activity = "Allow " + act + "?"
	}
	if a, ok := agent(); ok {
		e.PID, e.TTY = a.PID, a.TTY
	}
	e.Mux, _ = mux.Detect(getenv)
	return e, nil
}

// fromVibe rewrites a Mistral Vibe hook payload into the Claude Code events the daemon knows.
// A subagent's events belong to its parent session; its finished turn is not the parent's.
func fromVibe(p *payload) error {
	switch p.Name {
	case event.VibePreTool:
		p.Name = event.PreToolUse
	case event.VibePostTool:
		p.Name = event.PostToolUse
	case event.VibePostAgent:
		p.Name = event.Stop
		if p.ParentSessionID != "" {
			p.Name = event.PostToolUse
		}
	default:
		if p.Name != "" && strings.ToLower(p.Name) == p.Name {
			return fmt.Errorf("unsupported vibe hook event %q", p.Name)
		}
		return nil
	}
	if p.ParentSessionID != "" {
		p.SessionID = p.ParentSessionID
	}
	if p.ToolName != "" {
		p.ToolName = event.VibeTool(p.ToolName)
	}
	return nil
}

// Send posts the event to the daemon. It never blocks for long: hooks must not slow Claude Code down.
func Send(port int, e event.Event) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	c := http.Client{Timeout: 500 * time.Millisecond}
	resp, err := c.Post(fmt.Sprintf("http://127.0.0.1:%d/event", port), "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// Status is what the status line input tells the daemon about a session.
type Status struct {
	ID    string        `json:"session_id"`
	Ctx   *int          `json:"pct,omitempty"` // context usage in percent; nil before the first message
	Usage session.Usage `json:"usage,omitzero"`
}

// ParseStatus reads Claude Code's status line input: the session's context usage and the
// account's plan usage (5h and 7d windows, subscribers only). ok is false when it holds neither.
func ParseStatus(r io.Reader) (st Status, ok bool) {
	type window struct {
		Used  *float64 `json:"used_percentage"`
		Reset int64    `json:"resets_at"`
	}
	var in struct {
		SessionID string `json:"session_id"`
		Context   struct {
			Used *float64 `json:"used_percentage"`
		} `json:"context_window"`
		Limits struct {
			FiveHour window `json:"five_hour"`
			SevenDay window `json:"seven_day"`
		} `json:"rate_limits"`
	}
	if json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&in) != nil || in.SessionID == "" {
		return Status{}, false
	}
	pct := func(f float64) int { return int(math.Round(min(max(f, 0), 100))) }
	limit := func(w window) session.Limit {
		if w.Used == nil || w.Reset <= 0 {
			return session.Limit{}
		}
		return session.Limit{Pct: pct(*w.Used), Reset: time.Unix(w.Reset, 0)}
	}
	st = Status{ID: in.SessionID, Usage: session.Usage{FiveHour: limit(in.Limits.FiveHour), SevenDay: limit(in.Limits.SevenDay)}}
	if in.Context.Used != nil {
		p := pct(*in.Context.Used)
		st.Ctx = &p
	}
	return st, st.Ctx != nil || st.Usage != (session.Usage{})
}

// SendStatus posts a session's context usage and the plan usage to the daemon.
func SendStatus(port int, st Status) error {
	b, _ := json.Marshal(st)
	c := http.Client{Timeout: 300 * time.Millisecond}
	resp, err := c.Post(fmt.Sprintf("http://127.0.0.1:%d/ctx", port), "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
