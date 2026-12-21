import type { NavigationMenuItem } from "@nuxt/ui";

// useNavigation lists the pages of the sidebar. Logged-out visitors only see the tools that work without login.
export function useNavigation() {
  const { user, admin } = useAuth();

  const tools = computed<NavigationMenuItem[]>(() => [
    { label: "Raffles", icon: "i-lucide-ticket", to: "/raffles" },
    { label: "Checklists", icon: "i-lucide-list-checks", to: "/checklists", badge: user.value ? undefined : "login" },
    { label: "Export", icon: "i-lucide-file-down", to: "/export" },
    { label: "Event lookup", icon: "i-lucide-search", to: "/lookup" },
  ]);

  const tracker = computed<NavigationMenuItem[]>(() =>
    user.value
      ? [
          { label: "Clubs", icon: "i-lucide-tent", to: "/clubs" },
          { label: "Members", icon: "i-lucide-users", to: "/members" },
          { label: "Event stats", icon: "i-lucide-chart-column", to: "/event-stats" },
          { label: "Rewards", icon: "i-lucide-gift", to: "/rewards" },
          { label: "Wrapped", icon: "i-lucide-sparkles", to: "/wrapped" },
        ]
      : [],
  );

  const more = computed<NavigationMenuItem[]>(() => [
    { label: "API docs", icon: "i-lucide-book-open", to: "/api-docs" },
    ...(admin.value ? [{ label: "Admin", icon: "i-lucide-shield", to: "/admin" }] : []),
  ]);

  return { tools, tracker, more };
}
