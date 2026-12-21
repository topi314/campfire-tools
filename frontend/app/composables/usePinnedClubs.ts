import type { ClubSummary } from "~/types/clubs";

// usePinnedClubs are the clubs the user pinned, in their own order. The sidebar, the club list and the club page all
// read and change them here, so they stay in step.
export function usePinnedClubs() {
  const { user } = useAuth();
  const toast = useToast();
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

  const isPinned = (clubId: string) => clubs.value.some((club) => club.id === clubId);

  // setPinned pins or unpins a club. It returns false when that failed, after telling the user.
  async function setPinned(clubId: string, pinned: boolean): Promise<boolean> {
    const before = clubs.value;
    if (!pinned) clubs.value = clubs.value.filter((club) => club.id !== clubId);
    try {
      await api(`/clubs/${clubId}`, { method: "PATCH", body: { pinned } });
      await refresh();
      return true;
    } catch (err) {
      clubs.value = before;
      toast.add({ title: pinned ? "Could not pin the club" : "Could not unpin the club", description: errorMessage(err), color: "error" });
      return false;
    }
  }

  // reorder saves a new order, shown right away and undone when saving fails.
  async function reorder(next: ClubSummary[]) {
    const before = clubs.value;
    clubs.value = next;
    try {
      clubs.value = await api<ClubSummary[]>("/clubs/pinned", { method: "PUT", body: { clubIds: next.map((club) => club.id) } });
    } catch (err) {
      clubs.value = before;
      toast.add({ title: "Could not save the order", description: errorMessage(err), color: "error" });
    }
  }

  return { clubs, loaded, refresh, isPinned, setPinned, reorder };
}
