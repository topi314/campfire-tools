import type { LocationQuery } from "vue-router";

export interface EventsFilter {
  // YYYY-MM-DD, empty for no limit.
  from: string;
  to: string;
  // Only events of Community Ambassadors.
  ca: boolean;
  // The member ID of the event creator.
  creator: string;
  category: string;
}

// The query keys of the filter, which the API takes as they are.
const filterKeys = ["from", "to", "ca", "creator", "category"] as const;

function first(value: LocationQuery[string] | undefined): string {
  const v = Array.isArray(value) ? value[0] : value;
  return v ?? "";
}

// eventsFilterQuery is the part of a route query that belongs to the events filter, to keep the filter when switching between
// the stats, events and members of a club.
export function eventsFilterQuery(query: LocationQuery): Record<string, string> {
  const result: Record<string, string> = {};
  for (const key of filterKeys) {
    const value = first(query[key]);
    if (value) result[key] = value;
  }
  return result;
}

// useEventsFilter is the filter above the stats, events and members of a club. It lives in the URL, so filtered pages
// can be shared and survive a reload.
export function useEventsFilter() {
  const route = useRoute();
  const router = useRouter();

  const filter = computed<EventsFilter>(() => ({
    from: first(route.query.from),
    to: first(route.query.to),
    ca: first(route.query.ca) === "true",
    creator: first(route.query.creator),
    category: first(route.query.category),
  }));

  // params are the query parameters for the API.
  const params = computed(() => eventsFilterQuery(route.query));

  const active = computed(() => Object.keys(params.value).length);

  function update(next: Partial<EventsFilter>) {
    const merged = { ...filter.value, ...next };
    const query: LocationQuery = { ...route.query };
    for (const key of filterKeys) delete query[key];
    if (merged.from) query.from = merged.from;
    if (merged.to) query.to = merged.to;
    if (merged.ca) query.ca = "true";
    if (merged.creator) query.creator = merged.creator;
    if (merged.category) query.category = merged.category;
    router.replace({ query });
  }

  function reset() {
    update({ from: "", to: "", ca: false, creator: "", category: "" });
  }

  return { filter, params, active, update, reset };
}
