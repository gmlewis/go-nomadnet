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

import (
	"strings"
	"testing"

	"github.com/gmlewis/tcell/v2"
	"github.com/gmlewis/tview"
)

const (
	mentionOwnHash   = "464360ee59ed9938ba59f6677cf4ac4d"
	mentionAliceHash = "a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6"
)

// mentionStyleOpts are the render options the chat view uses with the default
// config: rrc_nick_colors and rrc_color_mention_timestamps are both on, and
// the justified layout is the default (NomadNetworkApp.py:159-166).
func mentionStyleOpts() RRCRenderOpts {
	return RRCRenderOpts{
		Theme:                  ThemeDark,
		Palette:                DefaultNickPalette(ThemeDark),
		NickColors:             true,
		ColorMentionTimestamps: true,
		JustifyMsgs:            true,
		OwnNick:                "glenn",
		OwnHash:                mentionOwnHash,
		nickSources:            map[string]string{"alice": mentionAliceHash, "glenn": mentionOwnHash},
	}
}

// mentionRunStyleFlags renders line into a simulation screen and reports the
// style attributes of the cells carrying target.
func mentionRunStyleFlags(t *testing.T, line, target string) (bold, reverse, underline bool) {
	t.Helper()
	const width = 195

	tv := tview.NewTextView().SetDynamicColors(true)
	tv.SetTextColor(tcell.NewHexColor(0xdddddd))
	tv.SetText(line)

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("simulation screen init: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(width, 3)
	tv.SetRect(0, 0, width, 3)
	tv.Draw(screen)

	row := make([]rune, 0, width)
	for x := range width {
		c, _, _, _ := cellContent(screen, x, 0)
		row = append(row, c)
	}
	want := []rune(target)
	start := -1
	for x := 0; x+len(want) <= width; x++ {
		match := true
		for i, r := range want {
			if row[x+i] != r {
				match = false
				break
			}
		}
		if match {
			start = x
			break
		}
	}
	if start < 0 {
		t.Fatalf("target %q not found in drawn row %q", target, string(row))
	}

	_, _, style, _ := cellContent(screen, start, 0)
	_, _, attrs := style.Decompose()
	return attrs&tcell.AttrBold != 0, attrs&tcell.AttrReverse != 0, attrs&tcell.AttrUnderline != 0
}

// TestMentionRendersBoldNotReverse pins the attribute both mention kinds carry.
// Python wraps an own mention and an other-nick mention in Micron `! ... `!,
// which toggles BOLD (MicronParser.py:613-614), around the mention/nick color:
//
//	message_body += f"`!`FT{own_nick_color}{mb}`f`!"    (Channels.py:1350)
//	message_body += f"`!`FT{nick_color}{mb}`f`!"        (Channels.py:1360)
//
// The Go port used the tview flag "r" (reverse video) instead, a different
// attribute. This is the non-Python guard for that bug; the live parity test
// below derives the same expectation from the installed reference.
func TestMentionRendersBoldNotReverse(t *testing.T) {
	t.Parallel()

	opts := mentionStyleOpts()
	for _, tc := range []struct {
		name   string
		text   string
		target string
	}{
		{"own mention", "hi @glenn how are you", "@glenn"},
		{"other-nick mention", "hi @alice how are you", "@alice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			msg := ChannelMessage{
				Room: "general", Nick: "alice", SrcHash: mentionAliceHash,
				Text: tc.text, TsMs: 1796240581682,
			}
			line := formatRRCMessageLines(msg, opts, 195)[0]
			bold, reverse, underline := mentionRunStyleFlags(t, line, tc.target)
			if !bold {
				t.Errorf("%v run is not bold; Python renders it bold", tc.target)
			}
			if reverse {
				t.Errorf("%v run is reverse-video; Python renders it bold", tc.target)
			}
			if underline {
				t.Errorf("%v run is underlined; Python renders it bold", tc.target)
			}
			// The span reset must clear the bold toggle so the body after the
			// mention is plain, as Python's closing `! toggle leaves it.
			afterBold, afterReverse, afterUnderline := mentionRunStyleFlags(t, line, "how")
			if afterBold || afterReverse || afterUnderline {
				t.Errorf("text after %v carries leaked attributes (bold=%v reverse=%v underline=%v), want none",
					tc.target, afterBold, afterReverse, afterUnderline)
			}
		})
	}
}

// mentionRun is one styled run of a rendered chat row, as Python's urwid
// canvas reports it (the style is an AttrSpec name such as
// "micron_8cacbb_default_,bold").
type mentionRun struct {
	Text  string `json:"text"`
	Style string `json:"style"`
}

// TestMentionStylePythonParity derives the expected mention attribute from the
// installed nomadnet reference: _message_widget renders each mention into its
// own urwid run, and the run's AttrSpec name states whether it is bold. The Go
// render must carry the same attributes.
func TestMentionStylePythonParity(t *testing.T) {
	t.Parallel()

	bodies := []string{"hi @glenn", "hi @alice"}

	const script = `
import json, sys
import RNS
RNS.loglevel = RNS.LOG_NONE
import urwid
import nomadnet
import nomadnet.ui
from nomadnet.ui.textui import Channels as C
from nomadnet.ui.textui import MicronParser as MP
MP.ensure_selected_styles = lambda: setattr(MP, "SELECTED_STYLES", MP.STYLES_DARK)

OWN_HASH = "464360ee59ed9938ba59f6677cf4ac4d"
ALICE_HASH = "a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6"

class UI: pass
class Identity:
    def __init__(self): self.hash = bytes.fromhex(OWN_HASH)
class RRC:
    def get_nickname(self): return "glenn"
class App:
    def __init__(self):
        nomadnet.NomadNetworkApp._shared_instance = self
        self.config = {"textui": {"theme": nomadnet.ui.TextUI.THEME_DARK}}
        self.ui = UI()
        self.ui.glyphs = {"arrow_l":"<","arrow_r":">","info":"i","warning":"!"}
        self.ui.screen = urwid.raw_display.Screen()
        self.ui.colormode = 2**24
        self.identity = Identity(); self.rrc = RRC()
        self.rrc_nick_colors = True
        self.rrc_mention_color = None
        self.rrc_color_mention_timestamps = True
        self.rrc_ui_render_micron = True
        self.rrc_ui_render_markdown = False
        self.rrc_ui_justify_msgs = True
        self.rrc_ui_space_msgs = False
        self.rrc_nick_colors_theme = None
class Hub:
    def __init__(self):
        self.nicks = {bytes.fromhex(ALICE_HASH): "alice", bytes.fromhex(OWN_HASH): "glenn"}
    def get_effective_nick(self): return "glenn"
class Msg:
    def __init__(self, text):
        self.nick = "alice"; self.text = text
        self.src = bytes.fromhex(ALICE_HASH)
        self.ts = 1796240581682; self.kind = "msg"

app = App()
hub = Hub()
bodies = json.load(sys.stdin)
out = []
for body in bodies:
    w = C._message_widget(app, hub, "general", Msg(body))
    canvas = w.render((195,), focus=False)
    found = []
    for row in canvas.content():
        for attr, _, text in row:
            if isinstance(text, (bytes, bytearray)):
                text = text.decode("utf-8", "replace")
            if text and "@" in text:
                found.append({"text": text, "style": str(attr)})
    out.append(found)
json.dump(out, sys.stdout)
`

	var want [][]mentionRun
	runPythonNomadnet(t, bodies, script, &want)
	if len(want) != len(bodies) {
		t.Fatalf("python returned %v rows, want %v", len(want), len(bodies))
	}

	opts := mentionStyleOpts()
	for i, body := range bodies {
		runs := want[i]
		if len(runs) != 1 {
			t.Fatalf("body %q: python mention runs = %+v, want exactly one", body, runs)
		}
		run := runs[0]
		wantBold := strings.Contains(run.Style, "bold")
		wantReverse := strings.Contains(run.Style, "reverse")
		wantUnderline := strings.Contains(run.Style, "underline")

		msg := ChannelMessage{
			Room: "general", Nick: "alice", SrcHash: mentionAliceHash,
			Text: body, TsMs: 1796240581682,
		}
		line := formatRRCMessageLines(msg, opts, 195)[0]
		gotBold, gotReverse, gotUnderline := mentionRunStyleFlags(t, line, run.Text)
		if gotBold != wantBold || gotReverse != wantReverse || gotUnderline != wantUnderline {
			t.Errorf("body %q run %q attributes (bold,reverse,underline) = (%v,%v,%v), want (%v,%v,%v) from Python style %q",
				body, run.Text, gotBold, gotReverse, gotUnderline, wantBold, wantReverse, wantUnderline, run.Style)
		}
	}
}
