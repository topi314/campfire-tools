package webapi

import (
	"net/url"
	"strings"

	"github.com/topi314/campfire-tools/internal/xquery"
)

// listPageSize is how many rows a page of a long list has when the request doesn't say.
const listPageSize = 100

// maxListPageSize is the biggest page a request can ask for.
const maxListPageSize = 500

// maxListPage keeps the offset of a page far away from overflowing.
const maxListPage = 1_000_000

// listQuery is which page of a long list to send, and its search and order.
type listQuery struct {
	Page     int
	PageSize int
	Search   string
	// Sort is the column to sort by, empty for the default order of the list.
	Sort string
	Desc bool
}

// parseListQuery reads page, size, q and sort. A sort with a leading "-" is descending.
func parseListQuery(query url.Values) listQuery {
	sort, desc := strings.CutPrefix(query.Get("sort"), "-")
	return listQuery{
		Page:     min(max(xquery.ParseInt(query, "page", 1), 1), maxListPage),
		PageSize: min(max(xquery.ParseInt(query, "size", listPageSize), 1), maxListPageSize),
		Search:   strings.TrimSpace(query.Get("q")),
		Sort:     sort,
		Desc:     desc,
	}
}

// listPage tells which page of a list was sent. A page after the last one becomes a page that exists, so the page
// can differ from the one asked for.
type listPage struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	// Matches is the number of rows on all pages.
	Matches int `json:"matches"`
}

// pageOf cuts the page out of rows.
func pageOf[T any](rows []T, page int, size int) ([]T, listPage) {
	last := max((len(rows)+size-1)/size, 1)
	page = min(max(page, 1), last)
	start := (page - 1) * size
	return rows[start:min(start+size, len(rows))], listPage{Page: page, PageSize: size, Matches: len(rows)}
}
