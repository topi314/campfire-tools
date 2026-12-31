import type { Settings } from "~/types/me";

// useTimeFormat formats times the way the user set in their settings. Without settings the device decides. source
// replaces the saved settings, like for a preview of unsaved ones.
export function useTimeFormat(source?: () => Pick<Settings, "timezone" | "hourCycle">) {
  const auth = useAuth();
  const settings = computed(() => (source ? source() : auth.settings.value));

  function options(extra: Intl.DateTimeFormatOptions): Intl.DateTimeFormatOptions {
    const opts: Intl.DateTimeFormatOptions = { ...extra };
    if (settings.value.timezone) opts.timeZone = settings.value.timezone;
    if (settings.value.hourCycle && (extra.hour || extra.timeStyle)) opts.hourCycle = settings.value.hourCycle;
    return opts;
  }

  // dayKey is the calendar day of a date in the chosen time zone, to tell today and yesterday apart.
  function dayKey(date: Date): string {
    return new Intl.DateTimeFormat("en-CA", options({ year: "numeric", month: "2-digit", day: "2-digit" })).format(date);
  }

  function formatTime(date: Date, format: "relative" | "date" | "datetime" | "precise" | "time" = "datetime"): string {
    const time = new Intl.DateTimeFormat(undefined, options({ hour: "numeric", minute: "2-digit" })).format(date);
    switch (format) {
      case "time":
        return time;
      case "date":
        return new Intl.DateTimeFormat(undefined, options({ dateStyle: "medium" })).format(date);
      // precise has seconds, for times that matter to the second, like when codes expire.
      case "precise":
        return new Intl.DateTimeFormat(undefined, options({ dateStyle: "medium", timeStyle: "medium" })).format(date);
      case "relative": {
        const now = new Date();
        const day = dayKey(date);
        if (day === dayKey(now)) return `Today at ${time}`;
        if (day === dayKey(new Date(now.getTime() - 86_400_000))) return `Yesterday at ${time}`;
        if (day === dayKey(new Date(now.getTime() + 86_400_000))) return `Tomorrow at ${time}`;
        return new Intl.DateTimeFormat(undefined, options({ dateStyle: "medium", timeStyle: "short" })).format(date);
      }
      default:
        return new Intl.DateTimeFormat(undefined, options({ dateStyle: "medium", timeStyle: "short" })).format(date);
    }
  }

  // timeZone is the zone times are shown in.
  const timeZone = computed(() => settings.value.timezone || Intl.DateTimeFormat().resolvedOptions().timeZone);

  return { formatTime, timeZone, options };
}
