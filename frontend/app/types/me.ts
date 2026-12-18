export interface User {
  id: string;
  username: string;
  displayName: string;
  avatarUrl: string;
}

export type Theme = "system" | "light" | "dark";
export type HourCycle = "" | "h12" | "h23";

export interface Settings {
  timezone: string;
  hourCycle: HourCycle;
  theme: Theme;
}

export interface Me {
  user: User | null;
  admin: boolean;
  settings: Settings;
}

export interface TimeZoneGroup {
  name: string;
  zones: { id: string; label: string }[];
}
