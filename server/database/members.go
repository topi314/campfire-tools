package database

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

func escapeILIKE(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// SearchMembers finds members by (part of) their username or display name, or by their ID. The results have no raw
// JSON ('{}').
func (d *Database) SearchMembers(ctx context.Context, query string, limit int) ([]Member, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}

	// Short queries match too many rows and are rarely useful.
	if len([]rune(query)) < 2 {
		return nil, nil
	}

	rows, err := d.Queries.SearchMembersByText(ctx, dbsqlc.SearchMembersByTextParams{
		LikePattern: "%" + escapeILIKE(query) + "%",
		Query:       query,
		RowLimit:    limit,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to search members: %w", err)
	}

	members := make([]Member, len(rows))
	for i, row := range rows {
		members[i] = Member(row)
	}
	return members, nil
}

// InsertMembers inserts or updates multiple members in one transaction, batchSize at a time.
// Fields which are an empty string will not be updated.
func (d *Database) InsertMembers(ctx context.Context, members []Member) error {
	if len(members) == 0 {
		return nil
	}
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		return insertMembers(ctx, q, members)
	})
}

func insertMembers(ctx context.Context, q *dbsqlc.Queries, members []Member) error {
	for chunk := range slices.Chunk(members, batchSize) {
		params := dbsqlc.UpsertMembersParams{
			Ids:          make([]string, len(chunk)),
			Usernames:    make([]string, len(chunk)),
			DisplayNames: make([]string, len(chunk)),
			AvatarUrls:   make([]string, len(chunk)),
			RawJsons:     make([]json.RawMessage, len(chunk)),
		}
		for i, member := range chunk {
			params.Ids[i] = member.ID
			params.Usernames[i] = member.Username
			params.DisplayNames[i] = member.DisplayName
			params.AvatarUrls[i] = member.AvatarURL
			params.RawJsons[i] = member.RawJSON
		}
		if err := q.UpsertMembers(ctx, params); err != nil {
			return fmt.Errorf("failed to create or update members: %w", err)
		}
	}
	return nil
}
