module github.com/gmlewis/go-nomadnet

go 1.26.4

require (
	github.com/creack/pty/v2 v2.0.1
	github.com/gmlewis/go-reticulum v0.160.0
	github.com/gmlewis/tcell/v2 v2.13.13
	github.com/gmlewis/tview v0.42.2
	github.com/mattn/go-runewidth v0.0.33
	github.com/mdp/qrterminal/v3 v3.2.1
	github.com/wago-org/wago v0.1.0-beta.18
	golang.design/x/clipboard v0.11.0
	golang.org/x/sys v0.51.0
	golang.org/x/term v0.49.0
	golang.org/x/text v0.45.0
)

require (
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/gdamore/encoding v1.0.1 // indirect
	github.com/lucasb-eyer/go-colorful v1.4.1 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	golang.design/x/x11 v0.2.0 // indirect
	golang.org/x/exp/shiny v0.0.0-20261218190411-d2ce13eaf1d9 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/mobile v0.0.0-20261210021432-8278c22f72ca // indirect
	rsc.io/qr v0.2.0 // indirect
)

// tcell fork (gmlewis/tcell): carries the inputLoop keychan/keyQ
// shutdown-deadlock guard, eventQ post quit-guard, cursor flicker
// optimization (showCursor position-unchanged shortcut + lastShowVisible
// tracking), always-on mode 2026 (synchronized output), and per-cell
// incremental rendering (forcedDirty flag — Put no longer clobbers
// lastStr, so unchanged cells are skipped by drawCell).
//	github.com/gdamore/tcell/v2 v2.13.10
// replace github.com/gdamore/tcell/v2 => github.com/gmlewis/tcell/v2 v2.13.11-0.20260824212538-e24b6c4fe8a2

// tview fork (gmlewis/tview): carries the fullRedraw flag (draw skips
// screen.Clear on normal redraws, relying on tcell per-cell dirty
// checking), SetFocus early-return when focus unchanged (eliminates
// redundant Blur/HideCursor cursor flicker), v0.42.0-compatible
// SetFocus/GetFocus (direct a.focus field), v0.42.0-style HasFocus
// methods on all containers, Box.Focus/Blur callback restoration,
// List.Draw adjustOffset call, and WordWrap/stripTags region-tag fix.
//	github.com/rivo/tview v0.42.0
// replace github.com/rivo/tview => github.com/gmlewis/tview v0.0.0-20260829232818-68e669800296
