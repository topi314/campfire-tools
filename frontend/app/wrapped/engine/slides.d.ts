import type { WrappedCatalogEntry, WrappedData, WrappedListLine, WrappedMemberStats, WrappedProject, WrappedSlide } from "~/types/wrapped";

export const MEMBER_STATS: [key: string, label: string, text: string, value: (m: WrappedMemberStats, data: WrappedData) => string][];
export function statChoices(id: string, data: WrappedData): [key: string, label: string][];
export const MAX_LINES: number;
export const CUSTOM_KINDS: Record<string, string>;
export function catalog(data: WrappedData, project: WrappedProject): WrappedCatalogEntry[];
export function buildSlides(data: WrappedData, project: WrappedProject): WrappedSlide[];
export function listLine(line: WrappedListLine | string): WrappedListLine;
