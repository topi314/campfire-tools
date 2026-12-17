package eventcategory

import (
	"slices"
	"strings"
)

const (
	Other   = "Other"
	NoEvent = "No Event"
	PvP     = "PvP"
)

var All = map[string][]string{
	"Raid Day":          {"Raid Day", "Mega Raid"},
	"Raid Hour":         {"Raid Hour"},
	"Max Monday":        {"Max Monday"},
	"Research Day":      {"Research Day"},
	"Hatch Day":         {"Hatch Day"},
	"Community Day":     {"Community Day", "Community Classic Day"},
	"Spotlight Hour":    {"Spotlight Hour"},
	"Max Battle":        {"Max Battle Weekend", "Max Battle Day", "Max Weekend", "Gigantamax", "GMAX"},
	"GO Tour":           {"GO Tour"},
	"GO Fest":           {"GO Fest"},
	"GO Fest Finale":    {"Finale"},
	"GO Wild Area":      {"GOWA", "GO Wild Area"},
	"Friendship Friday": {"Friendship Friday"},
	PvP:                 {"GO Battle", "Play! Pokémon", "Championship", "Worlds Watch Party"},
}

var Ordered = []string{
	"GO Wild Area",
	"GO Fest Finale",
	"GO Fest",
	"GO Tour",
	"Community Day",
	"Max Battle",
	"Research Day",
	"Hatch Day",
	"Friendship Friday",
	"Raid Day",
	"Raid Hour",
	"Max Monday",
	"Spotlight Hour",
	PvP,
}

// alsoNeeds is a word the name of an event needs on top of a pattern, so the leadup days before the Finale aren't one.
var alsoNeeds = map[string]string{"GO Fest Finale": "GO Fest"}

// addedLater are the categories that came after events were already stored as Other.
var addedLater = []string{PvP}

// splitFrom are the categories that came out of another one, events stored with that one move over.
var splitFrom = map[string]string{"GO Fest Finale": "GO Fest"}

var DigitalCodeExcluded = []string{
	"Friendship Friday",
}

func DigitalCodeExcludePatterns() []string {
	var patterns []string
	for _, category := range DigitalCodeExcluded {
		for _, name := range All[category] {
			patterns = append(patterns, "%"+name+"%")
		}
	}
	return patterns
}

func FromName(eventName string) string {
	eventName = strings.ToLower(strings.TrimSpace(eventName))
	if eventName == "" {
		return NoEvent
	}
	for _, category := range Ordered {
		if needs, ok := alsoNeeds[category]; ok && !strings.Contains(eventName, strings.ToLower(needs)) {
			continue
		}
		for _, pattern := range All[category] {
			if strings.Contains(eventName, strings.ToLower(pattern)) {
				return category
			}
		}
	}
	return Other
}

// Correct returns the category a stored event should have by now, by the name of its Campfire live event. Every GO Fest
// Finale meet gets its category, even when somebody picked another one. Of the others only those nobody picked change:
// NoEvent, because the live event may have been linked after the import, Other, when its category didn't exist at that
// time, and the one a category was split from.
func Correct(category string, liveEventName string) string {
	current := FromName(liveEventName)
	if current == "GO Fest Finale" || category == "" || category == NoEvent || (category == Other && slices.Contains(addedLater, current)) || splitFrom[current] == category {
		return current
	}
	return category
}

// Presets returns every category that isn't a custom one.
func Presets() []string {
	return append(slices.Clone(Ordered), Other, NoEvent)
}

func IsPreset(name string) bool {
	if name == Other || name == NoEvent {
		return true
	}
	_, ok := All[name]
	return ok
}

func Format(name string) string {
	if name == "" || IsPreset(name) {
		return name
	}
	return name + " (Custom)"
}

// Sort orders preset categories by Ordered, then Other, then No Event,
// then custom categories alphabetically.
func Sort(categories []string) []string {
	if len(categories) == 0 {
		return categories
	}

	index := make(map[string]struct{}, len(categories))
	for _, category := range categories {
		index[category] = struct{}{}
	}

	sorted := make([]string, 0, len(categories))
	for _, category := range Ordered {
		if _, ok := index[category]; ok {
			sorted = append(sorted, category)
			delete(index, category)
		}
	}
	if _, ok := index[Other]; ok {
		sorted = append(sorted, Other)
		delete(index, Other)
	}
	if _, ok := index[NoEvent]; ok {
		sorted = append(sorted, NoEvent)
		delete(index, NoEvent)
	}

	customs := make([]string, 0, len(index))
	for category := range index {
		customs = append(customs, category)
	}
	slices.Sort(customs)
	return append(sorted, customs...)
}
