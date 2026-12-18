export interface APITokenUsage {
  path: string;
  count: number;
  lastUsedAt: string;
}

export interface APIToken {
  id: number;
  // prefix is the start of the token, to tell tokens apart. The full token is only shown once.
  prefix: string;
  comment: string;
  createdAt: string;
  revokedAt: string | null;
  requests: number;
  lastUsedAt: string | null;
  usage: APITokenUsage[];
}

export interface WhitelistedUser {
  id: string;
  note: string;
  addedAt: string;
  addedByName: string;
  // username, displayName and avatarUrl are empty until the user logged in once.
  username: string;
  displayName: string;
  avatarUrl: string;
}

export interface EventResync {
  running: boolean;
  stopping: boolean;
  startedAt: string | null;
  finishedAt: string | null;
  clubs: number;
  clubsDone: number;
  currentClub: string;
  checked: number;
  missing: number;
  imported: number;
  failed: number;
  lastError: string;
}

export interface CampfireToken {
  id: number;
  token: string;
  expiresAt: string;
  email: string;
}

export interface Admin {
  apiTokens: APIToken[];
  // apiRequireToken tells whether the API rejects requests without a token.
  apiRequireToken: boolean;
  whitelist: WhitelistedUser[];
  outdatedCategories: number;
  resync: EventResync;
  campfireTokens: CampfireToken[];
}

// NewAPIToken is the answer of creating or regenerating a token, the only time it is shown.
export interface NewAPIToken {
  token: string;
}
