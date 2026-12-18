import type { ClubSummary } from "~/types/clubs";

// usePinnedClubs are the clubs the user pinned, shown at the top of the sidebar.
export function usePinnedClubs() {
  const { user } = useAuth();
  const clubs = useState<ClubSummary[]>("pinnedClubs", () => []);
  const loaded = useState("pinnedClubsLoaded", () => false);

  async function refresh() {
    if (!user.value) {
      clubs.value = [];
      return;
    }
    try {
      clubs.value = await api<ClubSummary[]>("/clubs/pinned");
    } catch {
      clubs.value = [];
    } finally {
      loaded.value = true;
    }
  }

  return { clubs, loaded, refresh };
}
