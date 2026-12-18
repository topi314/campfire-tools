// Types of the tools: raffles, checklists, the export and the event lookup. They mirror the Go JSON of
// server/web/tracker/web_tools_*.go and server/web/models.

export interface ToolMember {
  id: string;
  username: string;
  displayName: string;
  avatarUrl: string;
  isCommunityAmbassador: boolean;
}

export interface ToolUser {
  id: string;
  username: string;
  displayName: string;
  avatarUrl: string;
}

export interface ToolEvent {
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
  creator: ToolMember;
  createdByCommunityAmbassador: boolean;
  importedAt: string;
  accepted: number;
  checkIns: number;
}

export interface Raffle {
  id: number;
  token: string;
  title: string;
  winnerCount: number;
  onlyCheckedIn: boolean;
  singleEntry: boolean;
  createdAt: string;
  eventCount: number;
  // Made without login: everyone with the link can see and run it.
  public: boolean;
}

export interface Winner extends ToolMember {
  accepted: number;
  checkIns: number;
  confirmed: boolean;
  confirmedAt: string;
  hasConfirmedAt: boolean;
  marker: ToolUser;
  hasMarker: boolean;
  previous: boolean;
}

export interface RaffleLive {
  winners: Winner[];
  pastWinners: Winner[];
  blockedMembers: ToolMember[];
  users: ToolUser[];
  canBlock: boolean;
}

export interface RaffleDetail extends Raffle, RaffleLive {
  events: ToolEvent[];
}

export interface BlockedMember extends ToolMember {
  importedAt: string;
  blocked: boolean;
}

export interface BlockSearch {
  members: BlockedMember[];
  limited: boolean;
}

export interface ChecklistSummary {
  id: number;
  token: string;
  title: string;
  received: number;
  total: number;
  createdAt: string;
}

export interface ChecklistPerson {
  member: ToolMember;
  received: boolean;
  receivedAt: string | null;
  marker: ToolUser | null;
  checkIns: number;
}

export interface Checklist {
  id: number;
  token: string;
  title: string;
  public: boolean;
  onlyCheckedIn: boolean;
  createdAt: string;
  received: number;
  total: number;
  people: ChecklistPerson[];
  events: ToolEvent[];
  users: ToolUser[];
  syncError?: string;
}

export interface LookupClub {
  id: string;
  name: string;
  avatarUrl: string;
  createdByCommunityAmbassador: boolean;
  tracked: boolean;
}

export interface EventLookup {
  event: ToolEvent;
  club: LookupClub;
  checkedIn: ToolMember[];
  accepted: ToolMember[];
  totalAccepted: number;
  totalCheckIns: number;
  checkInRate: number;
}

export interface ToolClubEvents {
  club: LookupClub;
  events: ToolEvent[];
  creators: ToolMember[];
  categories: { value: string; label: string }[];
}

// The body of POST /api/web/export and /api/web/tools/clubs/{id}/export.
export interface ExportRequest {
  events: string;
  eventIds: string[];
  fields: string[];
  includeMissingMembers: boolean;
  combine: boolean;
}
