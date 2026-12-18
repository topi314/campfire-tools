package webapi

const searchMembersLimit = 100

func countUniqueClubs(groups ...[]ClubMemberEvents) int {
	seen := make(map[string]struct{})
	for _, groupList := range groups {
		for _, group := range groupList {
			seen[group.Club.ID] = struct{}{}
		}
	}
	return len(seen)
}
