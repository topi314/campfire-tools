import type { WrappedTheme } from "~/types/wrapped";

export interface DesignInfo {
  label: string;
  font: string;
  fixedFont?: boolean;
  transition?: string;
  elements?: boolean;
  presets: Record<string, Record<string, string> & { label: string }>;
  toggles: string[];
}
export const ELEMENTS: Record<string, Record<string, string> & { label: string }>;
export const DESIGN_INFO: Record<string, DesignInfo>;
export const DEFAULT_DESIGN: string;
export function swatchColors(design: string, theme: Partial<WrappedTheme>): string[];
