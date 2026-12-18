package tracker

type timeZoneOption struct {
	ID    string
	Label string
}

type timeZoneGroup struct {
	Name  string
	Zones []timeZoneOption
}

var timeZoneGroups = []timeZoneGroup{
	{Name: "UTC", Zones: []timeZoneOption{{ID: "UTC", Label: "UTC"}}},
	{Name: "Africa", Zones: []timeZoneOption{
		{ID: "Africa/Cairo", Label: "Cairo"},
		{ID: "Africa/Johannesburg", Label: "Johannesburg"},
	}},
	{Name: "America", Zones: []timeZoneOption{
		{ID: "America/Los_Angeles", Label: "Los Angeles"},
		{ID: "America/Denver", Label: "Denver"},
		{ID: "America/Chicago", Label: "Chicago"},
		{ID: "America/New_York", Label: "New York"},
		{ID: "America/Toronto", Label: "Toronto"},
		{ID: "America/Mexico_City", Label: "Mexico City"},
		{ID: "America/Sao_Paulo", Label: "São Paulo"},
	}},
	{Name: "Asia", Zones: []timeZoneOption{
		{ID: "Asia/Dubai", Label: "Dubai"},
		{ID: "Asia/Kolkata", Label: "Kolkata"},
		{ID: "Asia/Bangkok", Label: "Bangkok"},
		{ID: "Asia/Singapore", Label: "Singapore"},
		{ID: "Asia/Shanghai", Label: "Shanghai"},
		{ID: "Asia/Tokyo", Label: "Tokyo"},
		{ID: "Asia/Seoul", Label: "Seoul"},
	}},
	{Name: "Australia", Zones: []timeZoneOption{
		{ID: "Australia/Perth", Label: "Perth"},
		{ID: "Australia/Sydney", Label: "Sydney"},
	}},
	{Name: "Europe", Zones: []timeZoneOption{
		{ID: "Europe/London", Label: "London"},
		{ID: "Europe/Dublin", Label: "Dublin"},
		{ID: "Europe/Lisbon", Label: "Lisbon"},
		{ID: "Europe/Madrid", Label: "Madrid"},
		{ID: "Europe/Paris", Label: "Paris"},
		{ID: "Europe/Amsterdam", Label: "Amsterdam"},
		{ID: "Europe/Berlin", Label: "Berlin"},
		{ID: "Europe/Rome", Label: "Rome"},
		{ID: "Europe/Warsaw", Label: "Warsaw"},
		{ID: "Europe/Athens", Label: "Athens"},
		{ID: "Europe/Helsinki", Label: "Helsinki"},
		{ID: "Europe/Istanbul", Label: "Istanbul"},
	}},
	{Name: "Pacific", Zones: []timeZoneOption{
		{ID: "Pacific/Honolulu", Label: "Honolulu"},
		{ID: "Pacific/Auckland", Label: "Auckland"},
	}},
}

func knownTimeZone(id string) bool {
	for _, group := range timeZoneGroups {
		for _, zone := range group.Zones {
			if zone.ID == id {
				return true
			}
		}
	}
	return false
}
