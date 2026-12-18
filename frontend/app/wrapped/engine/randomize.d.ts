import type { WrappedTheme } from "~/types/wrapped";

export function trackFor(design: string): string;
export function randomTheme(current: WrappedTheme): WrappedTheme;
export function randomColors(theme: WrappedTheme): WrappedTheme;
export function contrast(a: string, b: string): number;
