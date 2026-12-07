// Copyright 2026 Glenn Lewis. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

// This file adapts the core RRC manager/hubs to the HubView interface that
// channels render, mirroring the SendDeps injection pattern.

package app

import (
	"github.com/gmlewis/go-reticulum/rrc"
)

// rrcHubView adapts a *rrc.RRCHub to the tui.HubView interface, reading live
// hub state through the RRCHub locked accessors so background RRC goroutines
// can mutate the hub without racing the UI render.
type rrcHubView struct {
	hub *rrc.RRCHub
}

// Name returns the hub's display name.
func (v rrcHubView) Name() string { return v.hub.GetHubName() }

// Status returns the hub's connection status as the rrc.Status* enum int
// (matches the tui HubView contract: 0=disconnected … 3=failed).
func (v rrcHubView) Status() int { return v.hub.GetHubStatus() }

// JoinedRooms returns the sorted list of joined room names.
func (v rrcHubView) JoinedRooms() []string { return v.hub.JoinedRoomList() }

// MessageRooms returns the sorted list of rooms that have message buffers.
func (v rrcHubView) MessageRooms() []string { return v.hub.MessageRoomList() }

// UnreadRooms returns the sorted list of rooms with unread messages.
func (v rrcHubView) UnreadRooms() []string { return v.hub.UnreadRoomList() }

// MentionRooms returns the sorted list of rooms with unread mentions.
func (v rrcHubView) MentionRooms() []string { return v.hub.MentionRoomList() }

// HubViews adapts the RRC manager's hubs to the HubView interface the
// channels list renders. The returned slice is built from a locked snapshot
// of the hub list, so AddHub/RemoveHub mutations on the RRC worker don't race
// the UI read. Returns a non-nil empty slice when there are no hubs.
func (a *App) HubViews() []HubView {
	if a.RRC == nil {
		return []HubView{}
	}
	hubs := a.RRC.HubsSnapshot()
	views := make([]HubView, len(hubs))
	for i, h := range hubs {
		views[i] = rrcHubView{hub: h}
	}
	return views
}

// AddressHex returns the hub's destination hash as lowercase hex.
func (v rrcHubView) AddressHex() string { return v.hub.HubAddressHex() }

// StatusText returns the detailed connection status text.
func (v rrcHubView) StatusText() string { return v.hub.GetStatusText() }

// ServerName returns the hub's ADVERTISED server name (Python hub.hub_name,
// set from the welcome envelope), empty until the hub connects.
func (v rrcHubView) ServerName() string { return v.hub.GetServerName() }

// HubVersion returns the hub's ADVERTISED version (Python hub.hub_version),
// empty until the hub connects.
func (v rrcHubView) HubVersion() string { return v.hub.GetHubVersion() }

// MOTD returns the hub's message of the day.
func (v rrcHubView) MOTD() string { return v.hub.GetMOTD() }

// AutoReconnect reports the auto-reconnect toggle state.
func (v rrcHubView) AutoReconnect() bool { return v.hub.GetAutoReconnect() }

// AutoList reports the auto room-list toggle state.
func (v rrcHubView) AutoList() bool { return v.hub.GetAutoList() }

// AutoWho reports the auto who toggle state.
func (v rrcHubView) AutoWho() bool { return v.hub.GetAutoWho() }

// AvailableRoomList returns the sorted names of the rooms the hub advertises
// but the client has not joined.
func (v rrcHubView) AvailableRoomList() []string { return v.hub.GetAvailableRoomList() }

// AvailableRoomTopics returns each advertised room's topic, keyed by room name
// (Python's "↳ topic" line in the hub-info Available rooms list,
// Channels.py:1806-1824).
func (v rrcHubView) AvailableRoomTopics() map[string]string {
	return v.hub.GetAvailableRoomTopics()
}

// MaxMsgBodyLimit returns the hub's live per-message body byte limit — the
// WELCOME-advertised max_msg_body_bytes, or the 350-byte default until the hub
// advertises one (Python's `self.hub.max_msg_body_bytes or 350`,
// Channels.py:879). Read through the hub's locked accessor on every call: the
// WELCOME can arrive after the room view was built, and a snapshot taken then
// would pin the composer's over-limit gate to the wrong value.
func (v rrcHubView) MaxMsgBodyLimit() int { return v.hub.MaxMsgBodyLimit() }

// EffectiveNick returns the nick this hub session presents to other members:
// the per-hub override when one is set, else the manager nickname (Python
// RRCHub.get_effective_nick). Read live for the same reason as the other
// accessors — a nick change must reach the next message render.
func (v rrcHubView) EffectiveNick() string { return v.hub.GetEffectiveNick() }

// compile-time guard: rrcHubView satisfies HubView.
var _ HubView = rrcHubView{}
