package webapi

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func countUniqueEventIDs(existing, additional []string) int {
	seen := make(map[string]struct{}, len(existing)+len(additional))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	for _, id := range additional {
		seen[id] = struct{}{}
	}
	return len(seen)
}

// eventInputs splits the pasted event links (one per line) and appends the picked event ids.
func eventInputs(text string, ids []string) (pasted []string, all []string) {
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			pasted = append(pasted, line)
		}
	}
	all = append(all, pasted...)
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			all = append(all, id)
		}
	}
	return pasted, all
}

// toolsResolveEventIDs turns event links and ids into Campfire event ids.
func (h *handler) resolveEventIDs(ctx context.Context, events []string) ([]string, error) {
	eg, egCtx := errgroup.WithContext(ctx)
	var ids []string
	var mu sync.Mutex
	for _, event := range events {
		eg.Go(func() error {
			eventID, err := h.FetchEventID(egCtx, event)
			if err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", event, err)
			}
			mu.Lock()
			defer mu.Unlock()
			ids = append(ids, eventID)
			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return ids, nil
}

// nonNil keeps empty lists as [] in JSON, so the website doesn't have to check for null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// avatarImageSize asks for another size of one of our /images URLs.
func avatarImageSize(imageURL string, size int) string {
	if imageURL == "" {
		return ""
	}
	base, _, _ := strings.Cut(imageURL, "?")
	return fmt.Sprintf("%s?size=%d", base, size)
}
