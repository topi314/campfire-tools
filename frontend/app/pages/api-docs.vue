<script setup lang="ts">
// The documentation of the public API (/api), which other sites and bots use with an API token.
useHead({ title: "API docs" });

const base = `${useRequestURL().origin}/api`;
const club = "b632fc8e-0b41-49de-ade2-21b0cd81db69";

interface Param {
  name: string;
  type: string;
  required?: boolean;
  description: string;
}

interface Example {
  label: string;
  code: string;
}

interface Endpoint {
  id: string;
  method: "GET" | "POST";
  path: string;
  title: string;
  summary: string;
  notes?: string[];
  pathParams?: Param[];
  queryParams?: Param[];
  body?: string;
  examples: Example[];
  responses: { status: string; description: string; example?: string }[];
}

const curl = (path: string, extra = "") => `curl -H "Authorization: Bearer cft_..."${extra} "${base}${path}"`;

const eventMembers = `[
  {
    "id": "E:...",
    "username": "topi314",
    "display_name": "topi",
    "avatar_url": "https://...",
    "badges": [],
    "rsvp_status": "CHECKED_IN"
  },
  {
    "id": "E:...",
    "username": "",
    "display_name": "",
    "avatar_url": "",
    "badges": null,
    "rsvp_status": "DECLINED"
  }
]`;

const eventJSON = (time: string, endTime: string, tail: string) => `[
  {
    "id": "88213c3f-d5fe-4fc9-acbe-e43671e36edc",
    "name": "Raidstunde: Terrakion",
    "address": "Some Address",
    "lat": 52.520008,
    "long": 13.404954,
    "cover_photo_url": "https://...",
    "details": "Event details",
    "url": "https://campfire.scopely.com/discover/meetup/88213c3f-d5fe-4fc9-acbe-e43671e36edc",
    "time": "${time}",
    "end_time": "${endTime}",
    "club": {
      "id": "${club}",
      "name": "Example Club",
      "avatar_url": "https://...",
      "badges": [],
      "created_by_community_ambassador": true,
      "creator": {
        "id": "E:...",
        "username": "topi314",
        "display_name": "topi",
        "avatar_url": "https://...",
        "badges": []
      }
    },
    "creator": {
      "id": "E:...",
      "username": "topi314",
      "display_name": "topi",
      "avatar_url": "",
      "badges": null
    },
    "discord_interested": 0,
    "created_by_community_ambassador": true,
    "badges": [],
    "campfire_live_event": {
      "id": "fbb2a356-3b5c-4722-b021-ffdb3591b4a1",
      "name": "Terrakion Raid Hour"
    },
${tail}
  }
]`;

const membersTail = `    "members": ${eventMembers.replaceAll("\n", "\n    ")}`;

const statsJSON = `{
  "generated_at": "2026-08-23T21:28:09Z",
  "stats": {
    "generated_from": "389 events",
    "data_as_of": "2026-08-23",
    "club": { "name": "Example Club" },
    "totals": {
      "events": 389,
      "unique_participants": 2090,
      "total_rsvps": 14569,
      "total_check_ins": 10599,
      "total_accepted": 3188,
      "total_declined": 782,
      "avg_check_ins_per_event": 27,
      "check_in_rate": 0.728,
      "first_event_date": "2024-03-17T13:00:00Z",
      "last_event_date": "2026-08-26T16:00:00Z",
      "biggest_event": { "id": "...", "name": "...", "date": "...", "address": "...", "rsvps": 311, "check_ins": 248, "accepted": 48, "declined": 15, "type": "go_tour" },
      "first_event": { "id": "...", "name": "...", "date": "...", "address": "...", "rsvps": 39, "check_ins": 6, "accepted": 23, "declined": 10, "type": "raid_day" }
    },
    "monthly": [
      { "month": "2024-03", "events": 4, "check_ins": 16, "rsvps": 87, "new_participants": 58, "cumulative_participants": 58 }
    ],
    "top_events": [
      { "id": "...", "name": "...", "date": "...", "address": "...", "rsvps": 311, "check_ins": 248, "accepted": 48, "declined": 15, "type": "go_tour" }
    ],
    "event_types": [
      { "type": "raid_day", "count": 189, "check_ins": 5014, "avg_check_ins": 27 }
    ],
    "loyalty": {
      "ever_checked_in": 772,
      "active_threshold": 5,
      "active_members": 318,
      "median_active": 13,
      "avg_active": 31,
      "tiers": [
        { "key": "intro", "range": "1", "casual": true, "people": 265 },
        { "key": "champion", "range": "217", "casual": false, "people": 1 }
      ],
      "elite": { "at_least_50": 54, "at_least_100": 23, "at_least_150": 12 }
    }
  }
}`;

const endpoints: Endpoint[] = [
  {
    id: "events",
    method: "GET",
    path: "/api/events",
    title: "Events",
    summary: "Loads events live from Campfire, with everyone who answered the RSVP and their status.",
    queryParams: [
      { name: "events", type: "string", required: true, description: "Comma-separated list of event links or IDs." },
    ],
    notes: [
      "Times are in UTC. Image URLs point to Campfire.",
      "`lat` and `long` are `null` when the event has no coordinates.",
      "`rsvp_status` is the Campfire RSVP status, like `ACCEPTED`, `DECLINED` or `CHECKED_IN`.",
    ],
    examples: [{ label: "Request", code: curl("/events?events=88213c3f-d5fe-4fc9-acbe-e43671e36edc,event2") }],
    responses: [
      { status: "200", description: "A JSON array of events.", example: eventJSON("2025-07-16T16:00:00Z", "2025-07-16T17:00:00Z", membersTail) },
      { status: "400", description: "The `events` parameter is missing or empty." },
    ],
  },
  {
    id: "club-events",
    method: "GET",
    path: "/api/clubs/{club_id}/events",
    title: "Club events",
    summary: "Returns the events of a club that are stored here, with everyone who answered the RSVP. With `upcoming=true` it returns only upcoming and running events, with counts instead of the people.",
    pathParams: [{ name: "club_id", type: "string", required: true, description: "The ID of the club." }],
    queryParams: [
      {
        name: "from",
        type: "RFC 3339 time",
        description: "Only events that start at or after this time, like `2025-01-01T00:00:00Z`.",
      },
      {
        name: "to",
        type: "RFC 3339 time",
        description: "Only events that start at or before this time, like `2025-03-31T23:59:59Z`.",
      },
      {
        name: "upcoming",
        type: "boolean",
        description: "When `true`, only upcoming and currently running events (their end time is now or later). `from` and `to` are ignored then. Defaults to `false`.",
      },
      {
        name: "timezone",
        type: "string",
        description: "IANA time zone name, like `Europe/Berlin`, for the times in the response. Defaults to `UTC`. Works with both modes.",
      },
    ],
    notes: [
      "Invalid `from`, `to` or `timezone` values are answered with `400`, also when `upcoming=true` is set.",
      "`lat` and `long` are `null` when the event has no coordinates.",
      "With `upcoming=true`, the events have no `members` list but `accepted` and `checked_in` counts, and the image URLs (`cover_photo_url`, the club's `avatar_url` and its creator's `avatar_url`) point to this site.",
    ],
    examples: [
      { label: "All events", code: curl(`/clubs/${club}/events`) },
      { label: "Time range", code: curl(`/clubs/${club}/events?from=2025-01-01T00:00:00Z&to=2025-03-31T23:59:59Z`) },
      { label: "Upcoming events", code: curl(`/clubs/${club}/events?upcoming=true&timezone=Europe/Berlin`) },
    ],
    responses: [
      {
        status: "200",
        description: "A JSON array of events, like the one of Events.",
        example: eventJSON("2025-07-16T18:00:00+02:00", "2025-07-16T19:00:00+02:00", membersTail),
      },
      {
        status: "200 (upcoming=true)",
        description: "A JSON array of upcoming events without members, but with counts. An empty list is `[]`.",
        example: eventJSON("2025-07-16T18:00:00+02:00", "2025-07-16T19:00:00+02:00", `    "accepted": 12,\n    "checked_in": 5`),
      },
      { status: "400", description: "`from`, `to` or `timezone` is invalid." },
      { status: "404", description: "The club has no stored events in the time range (only without `upcoming=true`)." },
    ],
  },
  {
    id: "club-stats",
    method: "GET",
    path: "/api/clubs/{club_id}/stats",
    title: "Club stats",
    summary: "Returns all-time statistics of a club: totals, monthly trends, top events, event types and member loyalty tiers.",
    pathParams: [{ name: "club_id", type: "string", required: true, description: "The ID of the club." }],
    notes: ["Answers are cached for 24 hours, on the server and with `Cache-Control: max-age=86400`."],
    examples: [{ label: "Request", code: curl(`/clubs/${club}/stats`) }],
    responses: [
      { status: "200", description: "The statistics as JSON.", example: statsJSON },
      { status: "404", description: "The club doesn't exist here." },
    ],
  },
  {
    id: "events-import",
    method: "POST",
    path: "/api/events",
    title: "Events import",
    summary: "Loads events from Campfire and stores them here, with their RSVPs.",
    body: "A JSON array of event links or IDs.",
    examples: [
      {
        label: "Request",
        code: `curl -X POST -H "Authorization: Bearer cft_..." -H "Content-Type: application/json" \\\n  -d '["88213c3f-d5fe-4fc9-acbe-e43671e36edc", "event2"]' \\\n  "${base}/events"`,
      },
    ],
    responses: [
      { status: "204", description: "The events were imported. No body." },
      { status: "400", description: "The body isn't a JSON array, or it is empty." },
    ],
  },
];

const methodColor = { GET: "success", POST: "info" } as const;

// inline renders `code` in the texts as code.
function inline(text: string): string {
  const escaped = text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
  return escaped.replace(/`([^`]+)`/g, '<code class="rounded bg-elevated px-1 py-0.5 font-mono text-[0.85em]">$1</code>');
}
</script>

<template>
  <AppPage title="API docs" icon="i-lucide-book-open">
    <div class="mx-auto grid w-full max-w-6xl gap-8 lg:grid-cols-[13rem_1fr]">
      <nav class="hidden lg:block">
        <div class="sticky top-0 flex flex-col gap-1 text-sm">
          <p class="mb-1 text-xs font-medium uppercase tracking-wider text-dimmed">On this page</p>
          <a href="#authentication" class="rounded px-2 py-1 text-muted hover:bg-elevated hover:text-default">Authentication</a>
          <a v-for="endpoint in endpoints" :key="endpoint.id" :href="`#${endpoint.id}`" class="flex items-center gap-2 rounded px-2 py-1 text-muted hover:bg-elevated hover:text-default">
            <UBadge :label="endpoint.method" :color="methodColor[endpoint.method]" variant="subtle" size="sm" class="font-mono w-11 justify-center" />
            {{ endpoint.title }}
          </a>
        </div>
      </nav>

      <div class="flex min-w-0 flex-col gap-6">
        <div class="flex flex-col gap-3">
          <p class="text-muted max-w-3xl">
            The API gives other sites and bots access to events and club stats. All answers are JSON, and all endpoints are under
            this base URL:
          </p>
          <div class="flex items-center gap-2">
            <code class="rounded-md bg-elevated px-3 py-2 font-mono text-sm ring-1 ring-default break-all">{{ base }}</code>
            <CopyButton :value="base" />
          </div>
        </div>

        <UCard id="authentication" class="scroll-mt-4">
          <template #header>
            <div class="flex items-center gap-2">
              <UIcon name="i-lucide-key-round" class="size-5 text-muted" />
              <h2 class="text-lg font-semibold">Authentication</h2>
            </div>
          </template>
          <div class="flex flex-col gap-4 text-sm">
            <p>
              Send your API token in the <code class="rounded bg-elevated px-1 py-0.5 font-mono">Authorization</code> header of every
              request. The admins of this site hand out tokens: ask one of them for a token.
            </p>
            <ApidocsCodeBlock code="Authorization: Bearer cft_..." />
            <ApidocsCodeBlock label="Example" :code="curl(`/clubs/${club}/stats`)" />
            <p>
              Requests with an unknown or revoked token are answered with
              <code class="rounded bg-elevated px-1 py-0.5 font-mono">401 Unauthorized</code>, and so are requests without a token
              once this site requires one. Most errors come as plain text, not JSON.
            </p>
          </div>
        </UCard>

        <UCard v-for="endpoint in endpoints" :id="endpoint.id" :key="endpoint.id" class="scroll-mt-4">
          <template #header>
            <div class="flex flex-col gap-2">
              <h2 class="text-lg font-semibold">{{ endpoint.title }}</h2>
              <div class="flex flex-wrap items-center gap-2">
                <UBadge :label="endpoint.method" :color="methodColor[endpoint.method]" variant="solid" class="font-mono" />
                <code class="font-mono text-sm break-all">{{ endpoint.path }}</code>
              </div>
            </div>
          </template>

          <div class="flex flex-col gap-5 text-sm">
            <p v-html="inline(endpoint.summary)" />

            <section v-if="endpoint.pathParams || endpoint.queryParams" class="flex flex-col gap-3">
              <template v-for="group in [
                { title: 'Path parameters', params: endpoint.pathParams },
                { title: 'Query parameters', params: endpoint.queryParams },
              ]" :key="group.title">
                <div v-if="group.params?.length">
                  <h3 class="mb-2 text-xs font-medium uppercase tracking-wider text-dimmed">{{ group.title }}</h3>
                  <ul class="divide-y divide-default rounded-lg ring-1 ring-default">
                    <li v-for="param in group.params" :key="param.name" class="flex flex-col gap-1 px-3 py-2.5 sm:flex-row sm:gap-4">
                      <div class="flex shrink-0 items-center gap-2 sm:w-44">
                        <code class="font-mono font-semibold">{{ param.name }}</code>
                        <UBadge v-if="param.required" label="required" color="error" variant="subtle" size="sm" />
                      </div>
                      <div class="flex flex-col gap-0.5">
                        <span class="text-xs text-dimmed">{{ param.type }}</span>
                        <span class="text-muted" v-html="inline(param.description)" />
                      </div>
                    </li>
                  </ul>
                </div>
              </template>
            </section>

            <section v-if="endpoint.body">
              <h3 class="mb-2 text-xs font-medium uppercase tracking-wider text-dimmed">Request body</h3>
              <p class="text-muted" v-html="inline(endpoint.body)" />
            </section>

            <section class="flex flex-col gap-2">
              <h3 class="text-xs font-medium uppercase tracking-wider text-dimmed">{{ endpoint.examples.length > 1 ? "Examples" : "Example" }}</h3>
              <ApidocsCodeBlock v-for="example in endpoint.examples" :key="example.label" :label="example.label" :code="example.code" />
            </section>

            <ul v-if="endpoint.notes" class="flex flex-col gap-1.5 text-muted">
              <li v-for="note in endpoint.notes" :key="note" class="flex gap-2">
                <UIcon name="i-lucide-info" class="mt-0.5 size-4 shrink-0 text-dimmed" />
                <span v-html="inline(note)" />
              </li>
            </ul>

            <section class="flex flex-col gap-3">
              <h3 class="text-xs font-medium uppercase tracking-wider text-dimmed">Responses</h3>
              <div v-for="response in endpoint.responses" :key="response.status" class="flex flex-col gap-2">
                <div class="flex flex-wrap items-center gap-2">
                  <UBadge :label="response.status" :color="response.status.startsWith('2') ? 'success' : 'warning'" variant="subtle" class="font-mono" />
                  <span class="text-muted" v-html="inline(response.description)" />
                </div>
                <ApidocsCodeBlock v-if="response.example" :code="response.example" />
              </div>
            </section>
          </div>
        </UCard>
      </div>
    </div>
  </AppPage>
</template>
