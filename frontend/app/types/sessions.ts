import type { ClubSummary } from "~/types/clubs";

// AskName is whether the claim page asks for a Trainername.
export type AskName = "no" | "optional" | "required";

// Recognize is how a session tells apart people who got codes already: by their device, with the fingerprint for
// devices without a tag; by both; or by the fingerprint only.
export type Recognize = "device" | "both" | "fingerprint";

export type HandoutSessionStatus = "upcoming" | "active" | "paused" | "ended";

// HandoutSession hands out codes of some rewards to everyone who scans its QR code, until they run out.
export interface HandoutSession {
  id: number;
  name: string;
  // clubId is the club the session is for, its picture is in the middle of the QR code.
  clubId: string | null;
  status: HandoutSessionStatus;
  createdAt: string;
  startsAt: string;
  endsAt: string;
  // pausedAt is when the session was paused, null when it isn't.
  pausedAt: string | null;
  // staticQr is a QR code that never changes, to print. Otherwise its link changes every qrInterval seconds and
  // works for qrValid seconds.
  staticQr: boolean;
  qrInterval: number;
  qrValid: number;
  askName: AskName;
  // maxPerAddress is how many people behind one network address can claim codes, 0 for any.
  maxPerAddress: number;
  recognize: Recognize;
  // eventId is the Campfire event of the session. With followEvent it starts and ends with the event.
  eventId: string | null;
  followEvent: boolean;
  // claims is how many people got codes.
  claims: number;
}

export interface HandoutSessionReward {
  id: number;
  name: string;
  expiresAt: string | null;
  expired: boolean;
  // unavailable is a reward people don't get codes of anymore: it was archived, or the creator of the session can't
  // reach it now.
  unavailable: boolean;
  // codesPerPerson is how many codes of the reward one person gets.
  codesPerPerson: number;
  codesLeft: number;
  codesClaimed: number;
}

export interface HandoutClaim {
  id: number;
  username: string;
  createdAt: string;
  codes: { code: string; rewardId: number; rewardName: string }[];
}

export interface HandoutSessionDetail {
  session: HandoutSession;
  club: ClubSummary | null;
  event: { id: string; name: string; time: string; endTime: string } | null;
  rewards: HandoutSessionReward[];
  claims: HandoutClaim[];
  // staticUrl is the link of the static QR code, empty when it changes.
  staticUrl: string;
}

// HandoutSessionLink is what the QR code shows right now. refreshAt is when it changes next, null when it never does.
export interface HandoutSessionLink {
  url: string;
  qrUrl: string;
  refreshAt: string | null;
}

export interface HandoutSessionForm {
  name: string;
  // clubId is empty for none; the QR code has our logo then.
  clubId: string;
  askName: AskName;
  maxPerAddress: number;
  recognize: Recognize;
  // eventId is empty for none.
  eventId: string;
  followEvent: boolean;
  // rewards are the rewards to hand out, each with how many of its codes one person gets.
  rewards: { rewardId: number; codesPerPerson: number }[];
  // startsAt is null to start right away.
  startsAt: string | null;
  // duration is in minutes.
  duration: number;
  staticQr: boolean;
  qrInterval: number;
  qrValid: number;
}

export interface ClaimReward {
  name: string;
  // codesPerPerson is how many codes of the reward one person gets; it is left out for the rewards of codes they got.
  codesPerPerson?: number;
  description: string;
  expiresAt: string | null;
}

// Claim is what the public claim page shows.
export interface Claim {
  session: {
    askName: AskName;
    name: string;
    status: HandoutSessionStatus;
    startsAt: string;
    endsAt: string;
    rewards: ClaimReward[];
  };
  // linkValid is false when the QR code changed too long ago to claim codes with it.
  linkValid: boolean;
  // claim is what the visitor got already, null when nothing yet.
  claim: {
    username: string;
    createdAt: string;
    codes: { code: string; storeUrl: string; reward: ClaimReward }[];
  } | null;
  // tag is the device tag to keep in local storage.
  tag: string;
  // visit is the stamp to send with the claim; only the status of a link gives one.
  visit: string;
  // knownName is the Trainername the device gave before, in any session; empty when none.
  knownName: string;
}
