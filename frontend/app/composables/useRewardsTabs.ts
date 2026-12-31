import type { NavigationMenuItem } from "@nuxt/ui";

// useRewardsTabs are the tabs of the rewards pages: the rewards with their codes, and the hand-out sessions that give
// codes of them to everyone who scans a QR code.
export function useRewardsTabs(): NavigationMenuItem[] {
  return [
    { label: "Rewards", icon: "i-lucide-gift", to: "/rewards", exact: true },
    { label: "Sessions", icon: "i-lucide-qr-code", to: "/rewards/sessions" },
  ];
}
