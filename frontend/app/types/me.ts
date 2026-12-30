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
  // cartoApiKey is added to the URLs of the map tiles. Empty when the server has none.
  cartoApiKey?: string;
  // esriApiKey is added to the URLs of the satellite tiles. Empty when the server has none.
  esriApiKey?: string;
}

export interface TimeZoneGroup {
  name: string;
  zones: { id: string; label: string }[];
}
