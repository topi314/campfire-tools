// A Discord user as the reward pages show them, like who imported or handed out a code.
export interface RewardUser {
  id: string;
  username: string;
  displayName: string;
  avatarUrl: string;
  importedAt: string;
}

export interface Reward {
  id: number;
  name: string;
  description: string;
  archived: boolean;
  // expiresAt is when the codes stop working, null when they don't expire. Sessions skip expired rewards.
  expiresAt: string | null;
  redeemedCodes: number;
  totalCodes: number;
}

export interface RewardCode {
  id: number;
  code: string;
  // qrUrl is the QR code image of the reward link.
  qrUrl: string;
  importedAt: string;
  importedBy: RewardUser;
  redeemCode: string;
  // redeemedAt and redeemedBy are set once the code was handed out.
  redeemedAt: string | null;
  redeemedBy: RewardUser | null;
  // visitedCount is how often the reward link was opened.
  visitedCount: number;
  // storeUrl opens the web store with the code filled in.
  storeUrl: string;
  // rewardUrl is the public reward link, the one in the QR code.
  rewardUrl: string;
}

export type RewardCodeFilter = "all" | "redeemed" | "unredeemed";

export interface RewardDetail {
  reward: Reward;
  codes: RewardCode[];
  filter: RewardCodeFilter;
}

export interface RewardHandOut {
  reward: Reward;
  // code is the next code to hand out, null when every code is handed out.
  code: RewardCode | null;
}

// RewardForm is the body to create or edit a reward. codes is pasted text with one code per line.
export interface RewardForm {
  name: string;
  description: string;
  expiresAt: string | null;
  codes: string;
}

// RedeemCode is what the public redeem page shows.
export interface RedeemCode {
  code: string;
  storeUrl: string;
}
