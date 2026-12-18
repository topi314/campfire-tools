package tracker

import (
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/web/models"
)

func getEventMembers(event campfire.Event, status string, sortBy string) []models.Member {
	var members []models.Member
	for _, rsvpStatus := range event.RSVPStatuses {
		if rsvpStatus.RSVPStatus != status {
			continue
		}
		member, ok := campfire.FindMember(rsvpStatus.UserID, event)
		if !ok {
			continue
		}
		members = append(members, models.NewMemberFromCampfire(member, event.ClubID, 32))
	}
	sortEventMembers(members, sortBy)
	return members
}
