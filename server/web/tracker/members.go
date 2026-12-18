package tracker

import (
	"github.com/topi314/campfire-tools/server/web/models"
)

const searchMembersLimit = 100

func countUniqueClubs(groups ...[]models.ClubMemberEvents) int {
	seen := make(map[string]struct{})
	for _, groupList := range groups {
		for _, group := range groupList {
			seen[group.Club.ID] = struct{}{}
		}
	}
	return len(seen)
}
