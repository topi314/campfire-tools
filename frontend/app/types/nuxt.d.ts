declare module "#app" {
  interface PageMeta {
    // The page needs a logged-in user.
    auth?: boolean;
    // The page is only for admins.
    admin?: boolean;
  }
}

export {};
