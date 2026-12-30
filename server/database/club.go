package database

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/topi314/campfire-tools/internal/geo"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// ClubCountry is the country code of the location in a club's raw JSON from Campfire, or "" without one.
func ClubCountry(rawJSON []byte) string {
	return locationCountry(clubLocation(rawJSON))
}

// clubLocation is the location in a club's raw JSON, as Campfire writes it.
func clubLocation(rawJSON []byte) string {
	var raw struct {
		Location string `json:"location"`
	}
	if err := json.Unmarshal(rawJSON, &raw); err != nil {
		return ""
	}
	return raw.Location
}

func locationCountry(location string) string {
	lat, lng, ok := campfire.ParseLocation(location)
	if !ok {
		return ""
	}
	country, _ := geo.CountryAt(lat, lng)
	return country.Code
}

// clubCountries are the countries of the clubs by their ids. A stored club whose location didn't move keeps its
// country, so the borders are only needed for new and moved clubs.
func clubCountries(ctx context.Context, q *dbsqlc.Queries, clubs []Club) (map[string]string, error) {
	ids := make([]string, len(clubs))
	for i, club := range clubs {
		ids[i] = club.ID
	}
	stored, err := q.GetClubLocations(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to get club locations: %w", err)
	}
	storedByID := make(map[string]dbsqlc.GetClubLocationsRow, len(stored))
	for _, club := range stored {
		storedByID[club.ID] = club
	}

	countries := make(map[string]string, len(clubs))
	for _, club := range clubs {
		location := clubLocation(club.RawJSON)
		if old, ok := storedByID[club.ID]; ok && old.Country != nil && old.Location == location {
			countries[club.ID] = *old.Country
			continue
		}
		countries[club.ID] = locationCountry(location)
	}
	return countries, nil
}

// InsertClubIfMissing stores a club that isn't stored yet, with its country. An existing club stays as it is.
func (d *Database) InsertClubIfMissing(ctx context.Context, arg dbsqlc.InsertClubIfMissingParams) error {
	stored, err := d.Queries.GetClubLocations(ctx, []string{arg.ID})
	if err != nil {
		return fmt.Errorf("failed to check for the club: %w", err)
	}
	if len(stored) > 0 {
		return nil
	}
	country := ClubCountry(arg.RawJSON)
	arg.Country = &country
	return d.Queries.InsertClubIfMissing(ctx, arg)
}

// FillClubCountries looks up the country of the clubs stored before it was kept, see ClubCountry.
func (d *Database) FillClubCountries(ctx context.Context) error {
	clubs, err := d.GetClubsWithoutCountry(ctx)
	if err != nil {
		return fmt.Errorf("failed to get clubs without country: %w", err)
	}
	if len(clubs) == 0 {
		return nil
	}
	for _, club := range clubs {
		country := ClubCountry(club.RawJSON)
		if err = d.UpdateClubCountry(ctx, dbsqlc.UpdateClubCountryParams{ID: club.ID, Country: &country}); err != nil {
			return fmt.Errorf("failed to update country of club %s: %w", club.ID, err)
		}
	}
	slog.InfoContext(ctx, "Filled in the countries of clubs", slog.Int("clubs", len(clubs)))
	return nil
}

// InsertClubs creates or updates the clubs in one transaction, and keeps their member counts of today.
func (d *Database) InsertClubs(ctx context.Context, clubs []Club) error {
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		countries, err := clubCountries(ctx, q, clubs)
		if err != nil {
			return err
		}
		for _, club := range clubs {
			country := countries[club.ID]
			if err := q.UpsertClub(ctx, dbsqlc.UpsertClubParams{
				ID:                           club.ID,
				Name:                         club.Name,
				AvatarURL:                    club.AvatarURL,
				CreatorID:                    club.CreatorID,
				CreatedByCommunityAmbassador: club.CreatedByCommunityAmbassador,
				RawJSON:                      club.RawJSON,
				Country:                      &country,
			}); err != nil {
				return fmt.Errorf("failed to create or update club: %w", err)
			}
			if err := q.SaveClubMemberCount(ctx, club.ID); err != nil {
				return fmt.Errorf("failed to save club member count: %w", err)
			}
		}
		return nil
	})
}
