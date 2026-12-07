// Copyright 2026 Glenn Lewis. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package tui

import "testing"

// effectiveNickHubView is a HubView whose only meaningful method is
// EffectiveNick; the room widget reads nothing else from the hub to resolve
// the local nick for self-mention detection.
type effectiveNickHubView struct {
	HubView // nil: every other method panics if the renderer ever calls one
	nick    string
}

func (h effectiveNickHubView) EffectiveNick() string { return h.nick }

// The local nick used for self-mention detection must reach the renderer.
// Python's _message_widget reads it from the hub on every render:
//
//	own_nick = hub.get_effective_nick() if hub is not None else app.rrc.get_nickname()
//	(Channels.py:1284-1292)
//
// The app installs its configured RRC nickname in RRCRender.OwnNick
// (cmd/gonomadnet/textui.go), so a room widget with no explicit local override
// must keep that value instead of replacing it with the zero value. Before the
// fix, renderOpts() always wrote rw.ownNick over it, and rw.ownNick is only set
// by SetOwnNick — which nothing in production calls — so the live client knew
// no own nick at all and never highlighted or detected a single @mention.
func TestRenderOptsKeepsAppWiredOwnNick(t *testing.T) {
	t.Parallel()

	app := NewApp(ThemeDark, GlyphUnicode, ColorModeTrue)
	app.RRCRender.OwnNick = "glenn"
	rw := NewRoomWidget(app, "hub", "general")

	if got := rw.renderOpts().OwnNick; got != "glenn" {
		t.Fatalf("renderOpts().OwnNick = %q, want %q (the app-wired RRC nickname)", got, "glenn")
	}
}

// When a hub is bound, its effective nick wins over the configured nickname,
// exactly as Python's hub.get_effective_nick() does: a per-hub nick override
// is what other members see and what self-mention detection must match.
func TestRenderOptsPrefersHubEffectiveNick(t *testing.T) {
	t.Parallel()

	app := NewApp(ThemeDark, GlyphUnicode, ColorModeTrue)
	app.RRCRender.OwnNick = "global-nick"
	rw := NewRoomWidget(app, "hub", "general")
	rw.hubView = effectiveNickHubView{nick: "hub-nick"}

	if got := rw.renderOpts().OwnNick; got != "hub-nick" {
		t.Fatalf("renderOpts().OwnNick = %q, want %q (hub.get_effective_nick)", got, "hub-nick")
	}
}

// The consequence of the wiring: a body naming the local user must register as
// a self-mention, which is what colors the timestamp and drives the mention
// UI (Channels.py:1342-1356).
func TestSelfMentionDetectedWithWiredOwnNick(t *testing.T) {
	t.Parallel()

	app := NewApp(ThemeDark, GlyphUnicode, ColorModeTrue)
	app.RRCRender.OwnNick = "glenn"
	app.RRCRender.ColorMentionTimestamps = true
	rw := NewRoomWidget(app, "hub", "general")

	opts := rw.renderOpts()
	if !hasOwnMention("hi @glenn, are you there?", opts.OwnNick) {
		t.Fatalf("hasOwnMention with wired OwnNick %q = false, want true", opts.OwnNick)
	}

	// The rendered timestamp is recolored for a self-mention only when the
	// own nick is known: rrc_color_mention_timestamps is on by default.
	msg := ChannelMessage{Room: "general", Nick: "alice", Text: "hi @glenn", TsMs: 1796240581682}
	if got, want := rrcTsColor(msg, opts), rrcOwnMentionColor(opts); got != want {
		t.Fatalf("self-mention timestamp color = %v, want the mention color %v", got, want)
	}
}
