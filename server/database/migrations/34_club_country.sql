-- The country of a club's location, as an ISO 3166-1 alpha-2 code, found offline from its coordinates when the club
-- is stored. Empty for clubs without a location, NULL until it was looked up. The server fills the NULL ones of
-- existing clubs once at start.
ALTER TABLE clubs
    ADD COLUMN club_country VARCHAR;
