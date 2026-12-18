package webapi

import (
	"cmp"
	"slices"
	"strings"
)

func sortEventMembers(members []Member, sortBy string) {
	slices.SortFunc(members, func(a, b Member) int {
		return compareEventMemberNames(a, b, sortBy)
	})
}

func sortEventMembersWithCheckIns(members []MemberWithCheckIns, sortBy string) {
	slices.SortFunc(members, func(a, b MemberWithCheckIns) int {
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

func compareEventMemberNames(a, b Member, sortBy string) int {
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
