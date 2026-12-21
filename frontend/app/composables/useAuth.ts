import type { Me, Settings } from "~/types/me";

// Concurrent callers share one request.
let inflight: Promise<void> | null = null;

// useAuth knows who is logged in. Many tools work without login, so a logged-out visitor is a normal state.
export function useAuth() {
  const me = useState<Me | null>("me", () => null);
  const colorMode = useColorMode();

  const user = computed(() => me.value?.user ?? null);
  const admin = computed(() => me.value?.admin ?? false);
  const settings = computed<Settings>(() => me.value?.settings ?? { timezone: "", hourCycle: "", theme: "system" });

  function refresh(): Promise<void> {
    if (inflight) return inflight;
    inflight = (async () => {
      try {
        me.value = await api<Me>("/me");
        // The theme is saved with the account, so it follows people to other devices.
        if (me.value.user) colorMode.preference = me.value.settings.theme;
      } catch {
        me.value = { user: null, admin: false, settings: { timezone: "", hourCycle: "", theme: "system" } };
      } finally {
        inflight = null;
      }
    })();
    return inflight;
  }

  async function ensure(): Promise<Me> {
    if (!me.value) await refresh();
    return me.value!;
  }

  async function logout() {
    await $fetch("/auth/logout", { method: "POST" });
    me.value = { user: null, admin: false, settings: settings.value };
    await navigateTo("/");
  }

  function setSettings(next: Settings) {
    if (me.value) me.value = { ...me.value, settings: next };
    colorMode.preference = next.theme;
  }

  return { me, user, admin, settings, refresh, ensure, logout, setSettings };
}
