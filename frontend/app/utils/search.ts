// Name search for lists of people, like the checklist.

// scoreField rates how well a lower-case value matches a lower-case query, -1 is no match. Names starting with the
// query come first, then names containing it, then names with its letters in order.
function scoreField(query: string, value: string): number {
  if (!query) return 0;
  if (!value) return -1;
  if (value.startsWith(query)) return 3000 - Math.min(value.length, 500);
  const at = value.indexOf(query);
  if (at >= 0) return 2000 - Math.min(at, 500);

  let qi = 0;
  let first = -1;
  let gaps = 0;
  let prev = -1;
  for (let i = 0; i < value.length && qi < query.length; i++) {
    if (value.charCodeAt(i) === query.charCodeAt(qi)) {
      if (first < 0) first = i;
      if (prev >= 0 && i > prev + 1) gaps += i - prev - 1;
      prev = i;
      qi++;
    }
  }
  if (qi < query.length) return -1;
  return 1000 - gaps - first;
}

// scorePerson returns the better score of a person's display name and username for the query. All three are compared
// in lower case.
export function scorePerson(query: string, displayName: string, username: string): number {
  const q = query.trim().toLowerCase();
  return Math.max(scoreField(q, displayName.toLowerCase()), scoreField(q, username.toLowerCase()));
}
