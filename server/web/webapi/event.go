package webapi

import (
	"github.com/topi314/campfire-tools/server/campfire"
)

func getEventMembers(event campfire.Event, status string, sortBy string) []Member {
	var members []Member
	for _, rsvpStatus := range event.RSVPStatuses {
		if rsvpStatus.RSVPStatus != status {
			continue
		}
		member, ok := campfire.FindMember(rsvpStatus.UserID, event)
		if !ok {
			continue
		}
		members = append(members, NewMemberFromCampfire(member, event.ClubID, 32))
	}
	sortEventMembers(members, sortBy)
	return members
}
