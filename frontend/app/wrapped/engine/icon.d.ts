import type { WrappedTheme } from "~/types/wrapped";

export interface IconColors {
  [key: string]: unknown;
}
export function iconColors(url: string): Promise<IconColors | null>;
export function iconTheme(theme: WrappedTheme, colors: IconColors): WrappedTheme;
