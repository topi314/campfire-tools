import type { WrappedTheme } from "~/types/wrapped";

export const FONTS: Record<string, { label: string; family: string; url: string }>;
export const COLOR_KEYS: [key: string, label: string][];
export const TOGGLE_KEYS: [key: string, label: string][];
export function presetTheme(design?: string, preset?: string): WrappedTheme;
export function normalizeTheme(theme: unknown): WrappedTheme;
export function chosenLook(theme: WrappedTheme): Partial<WrappedTheme>;
export function lookFor(design: string, theme: WrappedTheme): Partial<WrappedTheme>;
export function loadFont(key: string): Promise<boolean>;
export function toRGB(hex: string): [number, number, number];
