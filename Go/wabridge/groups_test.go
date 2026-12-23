package main

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

var (
	groupJID = types.NewJID("120363", types.GroupServer)
	knownLID = types.NewJID("900", types.HiddenUserServer)
	otherLID = types.NewJID("901", types.HiddenUserServer)
	phoneJID = types.NewJID("34600000000", types.DefaultUserServer)
)

func testPhoneFor(lid types.JID) types.JID {
	if lid == knownLID {
		return phoneJID
	}
	return lid
}

// A member is named by number whenever one is known, and keeps the LID beside it.
func TestParticipantsAreNamedByNumberWhereKnown(t *testing.T) {
	for name, c := range map[string]struct {
		in              types.GroupParticipant
		jid, phone, lid string
	}{
		"number":            {types.GroupParticipant{JID: phoneJID}, phoneJID.String(), "+34600000000", ""},
		"lid with a number": {types.GroupParticipant{JID: otherLID, LID: otherLID, PhoneNumber: phoneJID}, phoneJID.String(), "+34600000000", otherLID.String()},
		"lid in the map":    {types.GroupParticipant{JID: knownLID}, phoneJID.String(), "+34600000000", knownLID.String()},
		"lid alone":         {types.GroupParticipant{JID: otherLID}, otherLID.String(), "", otherLID.String()},
	} {
		got := describeParticipant(c.in, testPhoneFor)
		if got.JID != c.jid || got.Phone != c.phone || got.LID != c.lid {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestGroupMemberEvents(t *testing.T) {
	joined := joinedGroupMembers("1", &events.JoinedGroup{GroupInfo: types.GroupInfo{JID: groupJID,
		Participants: []types.GroupParticipant{{JID: phoneJID}, {JID: otherLID}}}}, testPhoneFor)
	if !joined.Complete || len(joined.Joined) != 2 || joined.Group != groupJID.String() {
		t.Errorf("joining a group: %+v", joined)
	}
	change := changedGroupMembers("1", &events.GroupInfo{JID: groupJID, Join: []types.JID{knownLID}, Leave: []types.JID{otherLID}}, testPhoneFor)
	if change == nil || change.Complete || change.Joined[0].JID != phoneJID.String() || change.Left[0].JID != otherLID.String() {
		t.Errorf("a change: %+v", change)
	}
	if changedGroupMembers("1", &events.GroupInfo{JID: groupJID, Name: &types.GroupName{Name: "x"}}, testPhoneFor) != nil {
		t.Error("a new name is not a change of members")
	}
}
