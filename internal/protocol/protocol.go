// Package protocol defines the JSON messages between daemon and device (one message per line).
package protocol

import (
	"time"

	"github.com/d135-1r43/cyberviber/internal/session"
)

type Session struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Branch     string `json:"branch,omitempty"`
	State      string `json:"state"`
	Activity   string `json:"activity"`
	Since      int64  `json:"since"`
	Ctx        int    `json:"ctx,omitempty"`
	Terminal   string `json:"terminal,omitempty"`
	Tab        int    `json:"tab,omitempty"`
	Mux        string `json:"mux,omitempty"`
	MuxShort   string `json:"mux_short,omitempty"`
	MuxSession string `json:"mux_session,omitempty"`
}

// Limit is one plan usage window: percent used and when it resets (unix seconds).
type Limit struct {
	Pct   int   `json:"pct"`
	Reset int64 `json:"reset"`
}

// Usage is the account's plan usage; a window is missing until Claude Code reports it
// (subscribers only) and again once it has reset.
type Usage struct {
	FiveHour *Limit `json:"five_hour,omitempty"`
	SevenDay *Limit `json:"seven_day,omitempty"`
}

type Sessions struct {
	Type     string    `json:"type"`
	Now      int64     `json:"now"`
	TZ       int       `json:"tz"` // the Mac's UTC offset in seconds, for the device clock
	Usage    *Usage    `json:"usage,omitempty"`
	Sessions []Session `json:"sessions"`
}

func FromSessions(now time.Time, list []session.Session, usage session.Usage) Sessions {
	_, tz := now.Zone()
	out := Sessions{Type: "sessions", Now: now.Unix(), TZ: tz, Sessions: make([]Session, 0, len(list))}
	limit := func(l session.Limit) *Limit {
		if !l.Known(now) {
			return nil
		}
		return &Limit{Pct: l.Pct, Reset: l.Reset.Unix()}
	}
	if u := (Usage{FiveHour: limit(usage.FiveHour), SevenDay: limit(usage.SevenDay)}); u.FiveHour != nil || u.SevenDay != nil {
		out.Usage = &u
	}
	for _, s := range list {
		out.Sessions = append(out.Sessions, Session{
			ID: s.ID, Name: s.Name, Branch: s.Branch, State: string(s.State), Activity: s.Activity,
			Since: s.Since.Unix(), Ctx: s.Ctx, Terminal: s.Terminal, Tab: s.Tab,
			Mux: s.Mux.Kind, MuxShort: s.Mux.Short(), MuxSession: s.Mux.Label(),
		})
	}
	return out
}

// Layouts and Themes are the ids the firmware knows (spec §4.2, §4.3).
var (
	Layouts = []string{"waybar", "tiling", "btop", "walker", "hyprlock"}
	Themes  = []string{"tokyo-night", "catppuccin", "gruvbox", "everforest", "kanagawa", "nord",
		"rose-pine", "matte-black", "osaka-jade", "ristretto", "catppuccin-latte"}
)

// Config changes the device's settings; empty fields stay as they are.
type Config struct {
	Type       string `json:"type"`
	Layout     string `json:"layout,omitempty"`
	Theme      string `json:"theme,omitempty"`
	Brightness int    `json:"brightness,omitempty"` // percent, 1–100
	DimAfter   *int   `json:"dim_after,omitempty"`  // minutes without activity, 0 = never dim
	USB        string `json:"usb,omitempty"`        // where the USB port points: "top" or "bottom" (screen turned by 180°)
}

// USBSides are the orientations the firmware knows; the screen stays portrait in both.
var USBSides = []string{"top", "bottom"}

// MaxDimAfter is the longest dim timeout the firmware accepts (minutes).
const MaxDimAfter = 1440

// Empty reports whether c changes nothing.
func (c Config) Empty() bool {
	return c.Layout == "" && c.Theme == "" && c.Brightness == 0 && c.DimAfter == nil && c.USB == ""
}

// Focus is sent by the device (or simulator) when a session is tapped.
type Focus struct {
	Type string `json:"type,omitempty"`
	ID   string `json:"id"`
}

// Focused answers a Focus request.
type Focused struct {
	Type   string `json:"type"`
	ID     string `json:"id"`
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
}
