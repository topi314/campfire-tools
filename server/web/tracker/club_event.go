package tracker

import (
	"cmp"
	"slices"
	"strings"

	"github.com/topi314/campfire-tools/server/web/models"
)

func sortEventMembers(members []models.Member, sortBy string) {
	slices.SortFunc(members, func(a, b models.Member) int {
		return compareEventMemberNames(a, b, sortBy)
	})
}

func sortEventMembersWithCheckIns(members []models.MemberWithCheckIns, sortBy string) {
	slices.SortFunc(members, func(a, b models.MemberWithCheckIns) int {
		switch sortBy {
		case "check-ins":
			if c := cmp.Compare(b.CheckIns, a.CheckIns); c != 0 {
				return c
			}
		case "check-ins-asc":
			if c := cmp.Compare(a.CheckIns, b.CheckIns); c != 0 {
				return c
			}
		}
		return compareEventMemberNames(a.Member, b.Member, sortBy)
	})
}

func compareEventMemberNames(a, b models.Member, sortBy string) int {
	if a.IsCommunityAmbassador != b.IsCommunityAmbassador {
		if a.IsCommunityAmbassador {
			return -1
		}
		return 1
	}

	nameCmp := strings.Compare(strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName))
	if nameCmp == 0 {
		nameCmp = strings.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username))
	}
	if nameCmp == 0 {
		nameCmp = strings.Compare(a.ID, b.ID)
	}
	if sortBy == "name-desc" {
		return -nameCmp
	}
	return nameCmp
}
