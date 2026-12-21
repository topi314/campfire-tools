import type { Club, Event, Member, MemberTotals } from "~/types/clubs";

export interface ImportedMember extends Member {
  importedAt: string;
}

export interface MemberSearch {
  members: ImportedMember[];
  // The most results a search returns.
  limit: number;
}

export interface MemberClubEvents {
  club: Club;
  events: Event[];
}

export interface MemberDetail {
  member: ImportedMember;
  checkedIn: MemberClubEvents[];
  missed: MemberClubEvents[];
  totals: MemberTotals;
}

export interface MetricGroup {
  anchorId: string;
  title: string;
  count: number;
  members: Member[];
}

export interface DayStat {
  label: string;
  checkIns: MetricGroup;
  accepted: MetricGroup;
}

export interface EventStatsClub {
  clubId: string;
  name: string;
  days: DayStat[];
  overall: DayStat;
  attendedAll: MetricGroup;
}

export interface WhereRow {
  member: Member;
  // In the order of clubNames.
  checkedIn: boolean[];
  clubCount: number;
  multiClub: boolean;
}

export interface EventStats {
  events: { key: string; name: string; days: string[] }[];
  clubs: { id: string; name: string }[];
  result: {
    eventName: string;
    multiClub: boolean;
    clubNames: string[];
    combined: EventStatsClub;
    perClub: EventStatsClub[] | null;
    where: WhereRow[] | null;
  } | null;
  errors: string[];
}
