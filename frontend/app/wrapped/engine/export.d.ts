import type { Renderer } from "./render.js";

export function exportStatus(realTime: boolean): string;
export const FORMATS: Record<string, string>;
export function availableFormats(canvas: HTMLCanvasElement): Promise<string[]>;
export function videoName(clubName: string, year: number): string;
export function download(blob: Blob, name: string): void;

export class Music {
  buffer: AudioBuffer | null;
  volume: number;
  wake(): Promise<void>;
  setVolume(volume: number): void;
  load(key: string | null, source: string | Blob | null): Promise<void>;
  play(offset: number, duration: number, destination?: MediaStreamAudioDestinationNode): void;
  stop(): void;
  dispose(): void;
}

export interface ExportOptions {
  format?: string;
  signal?: AbortSignal;
  onStart?: (realTime: boolean) => void;
  onProgress?: (progress: number) => void;
  onFinishing?: () => void;
}
export function exportVideo(renderer: Renderer, music: Music, options?: ExportOptions): Promise<{ blob: Blob; ext: string } | null>;
