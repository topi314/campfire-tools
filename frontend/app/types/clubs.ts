// ClubSummary is a club in lists, like the pinned clubs of the sidebar.
export interface ClubSummary {
  id: string;
  name: string;
  avatarUrl: string;
}

// Member is a Campfire member.
export interface Member {
  id: string;
  username: string;
  displayName: string;
  avatarUrl: string;
  isCommunityAmbassador: boolean;
}

export interface Club {
  id: string;
  name: string;
  avatarUrl: string;
  creator: Member;
  createdByCommunityAmbassador: boolean;
  autoEventImport: boolean;
  lastAutoEventImportedAt: string;
  // Set when Campfire no longer returns the club; auto import skips it then.
  unavailableAt: string | null;
  importedAt: string;
  address: string;
  location: string;
  mapUrl: string;
  lat: number | null;
  lng: number | null;
  // country is the ISO code of the country at the club's location, empty when it has none.
  country: string;
  countryName: string;
  members: number;
}

// ClubListItem is a club in the list of all clubs.
export interface ClubListItem extends Club {
  events: number;
  pinned: boolean;
}

// ClubDetail is a club with the pin of the logged-in user.
export interface ClubDetail extends Club {
  pinned: boolean;
}

export interface Event {
  id: string;
  name: string;
  coverPhotoUrl: string;
  clubAvatarUrl: string;
  details: string;
  address: string;
  location: string;
  mapUrl: string;
  time: string;
  endTime: string;
  finished: boolean;
  discordInterested: number;
  campfireLiveEventId: string;
  campfireLiveEventName: string;
  category: string;
  creator: Member;
  createdByCommunityAmbassador: boolean;
  importedAt: string;
  // Accepted counts everybody who said yes, the ones who checked in too.
  accepted: number;
  checkIns: number;
}

export interface TopEvent extends Event {
  checkInRate: number;
}

// ListPage tells which page of a long list the server sent.
export interface ListPage {
  page: number;
  pageSize: number;
  // The number of rows on all pages.
  matches: number;
}

export interface TopMember extends Member {
  // The place by check-ins, whatever the list is sorted by.
  rank: number;
  accepted: number;
  checkIns: number;
  checkInRate: number;
}

// MemberWithCheckIns is a member of an event with their check-ins at all meets of the club.
export interface MemberWithCheckIns extends Member {
  checkIns: number;
}

export interface Totals {
  events: number;
  checkIns: number;
  accepted: number;
  checkInRate: number;
}

export interface ClubOverview {
  totals: Totals;
  events: Event[];
}

export interface Quarter {
  name: string;
  value: string;
  // YYYY-MM-DD
  from: string;
  to: string;
}

export interface CategoryOption {
  value: string;
  label: string;
}

export interface EventsFilterOptions {
  quarters: Quarter[];
  creators: Member[];
  categories: CategoryOption[];
}

export interface EventCategoryStats {
  name: string;
  events: number;
  accepted: number;
  checkIns: number;
  checkInRate: number;
  // The share of all check-ins of the filter.
  totalCheckInRate: number;
}

export interface MonthStats {
  // YYYY-MM
  month: string;
  events: number;
  accepted: number;
  checkIns: number;
}

export interface ClubStats {
  categories: EventCategoryStats[];
  total: EventCategoryStats;
  months: MonthStats[];
  // The events that are over.
  eventTimes: EventTime[];
}

export interface EventTime {
  time: string;
  checkIns: number;
}

export interface ClubMemberStats {
  // Members who checked in per month. New ones never checked in at the club before.
  months: { month: string; new: number; returning: number }[];
  // How many members came how often.
  frequency: { label: string; members: number }[];
}

export interface ClubMemberCount {
  // A UTC day like "2026-12-25".
  day: string;
  members: number;
}

export interface DigitalCodeMonth {
  date: string;
  checkIns: number;
  // Only for months that aren't over yet.
  predictedCheckIns: number | null;
  codes: number;
  predictedCodes: number | null;
  // The number of the note about this month, 0 without one.
  noteMark: number;
}

export interface DigitalCodes {
  months: DigitalCodeMonth[];
  notes: { mark: number; text: string }[];
}

export interface LeagueGoals {
  quarter: string;
  goals: { name: string; goal: number; progress: number; projection: boolean }[];
  totalCheckIns: number;
  projectedCheckIns: number;
  days: number;
  daysElapsed: number;
  daysRemaining: number;
  daysElapsedPercent: number;
  biggestEvent: {
    id: string;
    name: string;
    coverPhotoUrl: string;
    accepted: number;
    checkIns: number;
    checkInRate: number;
  } | null;
  minBiggestEventCheckIns: number;
}

export interface ClubEvents {
  events: TopEvent[];
  totals: Totals;
}

export interface ClubMembers extends ListPage {
  members: TopMember[];
  // The number of members and the totals of the events filter, whatever the search and page.
  memberCount: number;
  totals: Totals;
}

export interface MemberTotals {
  checkIns: number;
  // Missed are the events the member accepted but didn't check in to.
  missed: number;
  clubs?: number;
  checkInRate: number;
}

export interface ClubMemberDetail {
  member: Member;
  importedAt: string;
  club: Club;
  checkedIn: Event[];
  missed: Event[];
  totals: MemberTotals;
}

export type EventStatus = "upcoming" | "running" | "finished";

export interface EventDetail {
  event: Event;
  status: EventStatus;
  club: Club;
  categories: CategoryOption[];
  totals: Totals;
}

export interface EventMembers extends ListPage {
  members: MemberWithCheckIns[];
}

export interface RefreshedEvent {
  // Campfire doesn't have the event anymore, so it was deleted.
  deleted: boolean;
  clubId: string;
}

export interface EventImportResult {
  imported: number;
  warnings: string[];
}

export type ClubImportStatus = "pending" | "completed" | "failed";

export interface ClubImportJob {
  id: number;
  club: ClubSummary;
  createdAt: string;
  completedAt: string;
  lastTriedAt: string;
  status: ClubImportStatus;
  // Only admins get the error.
  error?: string;
}
