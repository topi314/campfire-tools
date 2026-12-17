package eventcategory

import "testing"

func TestFromName(t *testing.T) {
	for name, want := range map[string]string{
		"": NoEvent,
		"GO Battle Weekend: Tales of Transformation Day 2": PvP,
		"Play! Pokémon":                              PvP,
		"World Championship Series Celebrations":     PvP,
		"Mérida Pokémon Regional Championships 2026": PvP,
		"Worlds Watch Party - Sunday":                PvP,
		"Gigantamax Pikachu Max Battle Day":          "Max Battle",
		"GO Fest 2026: Global, Day 1":                "GO Fest",
		"GO Fest 2026: Mega Finale - Day 1":          "GO Fest Finale",
		"Pokémon GO Fest 2025: Max Finale Day 2":     "GO Fest Finale",
		"Max Finale Leadup - Day 3":                  Other,
		"Into the Wild Day 2":                        Other,
	} {
		if got := FromName(name); got != want {
			t.Errorf("FromName(%q) = %q, want %q", name, got, want)
		}
	}
	for category := range All {
		if FromName(alsoNeeds[category]+" "+All[category][0]) != category {
			t.Errorf("%s isn't in Ordered", category)
		}
	}
}

func TestCorrect(t *testing.T) {
	for _, tt := range []struct{ category, name, want string }{
		{NoEvent, "Zekrom Raid Hour", "Raid Hour"},
		{NoEvent, "", NoEvent},
		{Other, "Play! Pokémon", PvP},
		{"GO Fest", "GO Fest 2026: Mega Finale - Day 1", "GO Fest Finale"},
		{"GO Fest", "GO Fest 2026: Global, Day 1", "GO Fest"},
		{Other, "Max Finale Leadup - Day 3", Other},
		// The Finale even when somebody picked another category.
		{"Raid Day", "GO Fest 2026: Mega Finale - Day 2", "GO Fest Finale"},
		{"Our own", "Pokémon GO Fest 2025: Max Finale Day 1", "GO Fest Finale"},
		// Somebody picked these.
		{Other, "Zekrom Raid Hour", Other},
		{"Community Day", "Play! Pokémon", "Community Day"},
		{"Our own", "Zekrom Raid Hour", "Our own"},
	} {
		if got := Correct(tt.category, tt.name); got != tt.want {
			t.Errorf("Correct(%q, %q) = %q, want %q", tt.category, tt.name, got, tt.want)
		}
	}
}
