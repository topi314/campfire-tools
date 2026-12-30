// Wrapped: what the backend sends (server/web/tracker/*wrapped*.go) and the projects the editor keeps.

// WrappedClubInfo is the part of a club (models.Club) the Wrapped pages show.
export interface WrappedClubInfo {
  id: string;
  name: string;
  avatarUrl: string;
  createdByCommunityAmbassador: boolean;
}

export interface WrappedSaved {
  version: number;
  savedAt: string;
  savedBy: string;
  // mine is whether the current user saved it.
  mine: boolean;
}

export interface WrappedClub {
  id: string;
  name: string;
  avatarURL: string;
}

export interface WrappedTotals {
  events: number;
  checkIns: number;
  uniqueTrainers: number;
  newTrainers: number;
  hours: number;
}

export interface WrappedEvent {
  id: string;
  name: string;
  coverURL: string;
  time: string;
  category: string;
  checkIns: number;
}

export interface WrappedTrainer {
  id: string;
  displayName: string;
  avatarURL: string;
  checkIns: number;
  rsvps: number;
  noShows: number;
  noShowRate: number;
}

export interface WrappedCandidate {
  id: string;
  name: string;
  username?: string;
  avatarURL?: string;
  checkIns: number;
}

export interface WrappedMemberStats {
  id: string;
  displayName: string;
  avatarURL: string;
  checkIns: number;
  showUpRate: number;
  monthsActive: number;
  favorite: string;
  firstCheckIn: string;
}

export interface WrappedTrack {
  name: string;
  url: string;
}

// WrappedData are the numbers of a club's year. The slides are built from them in the browser.
export interface WrappedData {
  club: WrappedClub;
  year: number;
  prevYear: number;
  totals: WrappedTotals;
  prevTotals: WrappedTotals | null;
  growth: Record<string, number | null>;
  bigEvents: { name: string; coverURL: string; meets: number; checkIns: number; list: WrappedEvent[] }[];
  topEvents: WrappedEvent[];
  bestMeets: { name: string; meets: number; checkIns: number; avgCheckIns: number; coverURL: string }[];
  categories: { name: string; events: number; checkIns: number }[];
  categoryTop: Record<string, WrappedEvent[]>;
  topTrainers: WrappedTrainer[];
  newbies: { count: number; top: WrappedTrainer[] };
  months: { month: number; events: number; checkIns: number }[];
  flaky: WrappedTrainer[];
  noShows: WrappedTrainer[];
  music: WrappedTrack[];
  candidates: WrappedCandidate[];
  insights: Record<string, unknown>;
  onlyCA: boolean;
  caEvents: number;
  allEvents: number;
  saved?: WrappedSaved | null;
  // years are the years of the club to pick from, newest first. Only the website API sends them.
  years?: number[];
  // members are the stats of the members of the year. The browser fetches them one by one.
  members?: WrappedMemberStats[];
}

// WrappedInfo tells which years a club has and what is saved for one of them.
export interface WrappedInfo {
  club: WrappedClubInfo;
  year: number;
  years: number[];
  saved: WrappedSaved | null;
}

export interface WrappedGalleryItem {
  clubId: string;
  clubName: string;
  avatarUrl: string;
  year: number;
  version: number;
  savedAt: string;
  posterUrl: string;
  savedBy: string;
}

export interface WrappedGalleryClub {
  id: string;
  name: string;
  avatarUrl: string;
  events: number;
  pinned: boolean;
}

export interface WrappedGallery {
  clubs: WrappedGalleryClub[];
  saved: WrappedGalleryItem[];
}

// The project of the editor, see defaultProject in wrapped/engine/store.js.

export interface WrappedTheme {
  design: string;
  preset: string;
  font: string;
  grain: boolean;
  blobs: boolean;
  transition: string;
  pictures: string;
  logo: string;
  creatureMoves: string;
  creatureEnter: string;
  intro: string;
  mono: boolean;
  element: string;
  // The colors, see COLOR_KEYS in themes.js.
  [key: string]: string | boolean;
}

export interface WrappedListLine {
  name: string;
  detail: string;
}

export interface WrappedCustomSlide {
  kind: "list" | "text" | "photo";
  title: string;
  lines: (WrappedListLine | string)[];
  ranks: boolean;
  text: string;
  caption: string;
  photos: string[];
}

export interface WrappedProject {
  version: number;
  clubName: string;
  language: string;
  seconds: number;
  transitionSpeed: number;
  seed: number;
  order: string[];
  enabled: Record<string, boolean>;
  anonymous: Record<string, boolean>;
  custom: Record<string, WrappedCustomSlide>;
  headerPhotos: Record<string, string>;
  backgrounds: Record<string, string>;
  titles: Record<string, string>;
  hidden: Record<string, Record<string, boolean> | undefined>;
  farewell: string;
  transitions: Record<string, string>;
  elements: Record<string, string>;
  member: {
    ids: string[];
    places: Record<string, number>;
    message: string;
    hidden: Record<string, boolean>;
    reveal: "spotlight" | "design";
  };
  timeZone: string;
  onlyCA: boolean;
  topCount: number;
  excluded: { id: string; name: string }[];
  theme: WrappedTheme;
  music: { source: "track" | "custom" | "none"; track: string };
}

// WrappedCatalogEntry is a slide in the editor's list, see catalog in slides.js.
export interface WrappedCatalogEntry {
  id: string;
  label: string;
  available: boolean;
  enabled: boolean;
  defaultOn: boolean;
  custom?: boolean;
  kind?: string;
  note?: string;
  sensitive?: boolean;
}

// WrappedSlide is a slide the renderer draws, see buildSlides in slides.js.
export interface WrappedSlide {
  id: string;
  kind: string;
  title?: string;
  defaultTitle?: string;
  transition?: string;
  stage?: string;
  [key: string]: unknown;
}

// ShownWrapped is a saved Wrapped that the player shows.
export interface ShownWrapped {
  data: WrappedData;
  project: WrappedProject;
  slides: WrappedSlide[];
}
