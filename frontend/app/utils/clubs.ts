import { h, type InjectionKey, type Ref } from "vue";
import { UButton } from "#components";
import type { ClubDetail, Event, EventStatus } from "~/types/clubs";

// clubKey hands the club of a club page to its tabs.
export const clubKey: InjectionKey<Ref<ClubDetail | null | undefined>> = Symbol("club");

interface SortableColumn {
  getIsSorted(): false | "asc" | "desc";
  toggleSorting(desc?: boolean): void;
}

// clubsSortHeader is a table header that sorts the column on click. Numbers sort high to low first.
export function clubsSortHeader(label: string, options: { align?: "right"; numeric?: boolean } = {}) {
  return ({ column }: { column: SortableColumn }) => {
    const sorted = column.getIsSorted();
    const icon = sorted === "asc" ? "i-lucide-arrow-up-narrow-wide" : sorted === "desc" ? "i-lucide-arrow-down-wide-narrow" : "i-lucide-arrow-up-down";
    return h(UButton, {
      color: "neutral",
      variant: "ghost",
      size: "sm",
      label,
      trailingIcon: icon,
      class: options.align === "right" ? "-mr-2.5 ml-auto flex" : "-ml-2.5",
      "aria-label": `Sort by ${label}`,
      onClick: () => {
        if (!sorted) column.toggleSorting(!!options.numeric);
        else column.toggleSorting(sorted === "asc");
      },
    });
  };
}

// numberColumnMeta right-aligns a number column.
export const numberColumnMeta = { class: { th: "text-right", td: "text-right tabular" } };

// checkInRateText writes a percentage with one decimal, or two below 1%. Only a real 0 is "0%", and only a real 100 "100%".
export function checkInRateText(rate: number): string {
  if (rate > 0 && rate < 0.01) return `<${(0.01).toLocaleString()}%`;
  const shown = rate < 100 ? Math.min(rate, 99.9) : rate;
  return `${shown.toLocaleString(undefined, { maximumFractionDigits: rate < 1 ? 2 : 1 })}%`;
}

// eventStatus tells whether an event is still to come, running or over.
export function eventStatus(event: Pick<Event, "time" | "endTime" | "finished">): EventStatus {
  const now = Date.now();
  const end = new Date(event.endTime).getTime();
  const start = new Date(event.time).getTime();
  if (event.finished || (new Date(event.endTime).getFullYear() > 1 && end <= now)) return "finished";
  if (new Date(event.time).getFullYear() > 1 && start > now) return "upcoming";
  return "running";
}

export const eventStatusBadge: Record<EventStatus, { label: string; color: "info" | "success" | "neutral"; icon: string }> = {
  upcoming: { label: "Upcoming", color: "info", icon: "i-lucide-calendar-clock" },
  running: { label: "Running", color: "success", icon: "i-lucide-radio" },
  finished: { label: "Finished", color: "neutral", icon: "i-lucide-flag" },
};

// monthAxis is a month as BarChart labels it: its short name below the bar, and the year below the months of a year.
export function monthAxis(month: string) {
  const [year, m] = month.split("-").map(Number);
  const short = new Intl.DateTimeFormat(undefined, { month: "short", timeZone: "UTC" }).format(new Date(Date.UTC(year!, (m ?? 1) - 1, 1)));
  return { label: monthLabel(month), short, year: String(year) };
}

// monthLabel turns "2026-03" into "Mar 2026".
export function monthLabel(month: string, style: "short" | "long" = "short"): string {
  const [year, m] = month.split("-").map(Number);
  return new Intl.DateTimeFormat(undefined, { month: style, year: "numeric", timeZone: "UTC" }).format(new Date(Date.UTC(year!, (m ?? 1) - 1, 1)));
}

export function countLabel(count: number, one: string, many = `${one}s`): string {
  return `${count.toLocaleString()} ${count === 1 ? one : many}`;
}

// compareClubNames sorts club names A to Z by their first letter or digit. Many names start with emojis or brackets,
// which would otherwise all sort before A.
export function compareClubNames(a: string, b: string): number {
  return nameCollator.compare(clubSortKey(a), clubSortKey(b));
}

// One collator for all comparisons: localeCompare with options builds a new one each time, which adds up for hundreds
// of clubs.
const nameCollator = new Intl.Collator(undefined, { sensitivity: "base" });

const clubSortKey = (name: string) => name.replace(/^[^\p{L}\p{N}]+/u, "");

// clubLetter is the letter of the jump bar a club belongs to: A to Z by the first letter of its sort key, with accents
// dropped (Ä is A), and "#" for digits and other scripts.
export function clubLetter(name: string): string {
  const first = clubSortKey(name).normalize("NFD").charAt(0).toUpperCase();
  return first >= "A" && first <= "Z" ? first : "#";
}

// countryFlag is the flag emoji of an ISO country code like "DE".
export function countryFlag(code: string): string {
  if (!/^[A-Z]{2}$/.test(code)) return "";
  return String.fromCodePoint(...[...code].map((char) => 0x1f1e6 + char.charCodeAt(0) - 65));
}

let regionNames: Intl.DisplayNames | undefined;

// countryName is the name of a club's country in the user's language, or its code when Intl doesn't know it.
export function countryName(club: { country: string }): string {
  if (!club.country) return "";
  try {
    regionNames ??= new Intl.DisplayNames(undefined, { type: "region" });
    return regionNames.of(club.country) || club.country;
  } catch {
    return club.country;
  }
}
