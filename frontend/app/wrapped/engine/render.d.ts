import type { WrappedSlide, WrappedTheme } from "~/types/wrapped";

export const W: number;
export const H: number;

export interface RendererOptions {
  // resolveImage turns a picture of a slide into a URL, null while it isn't there yet.
  resolveImage: (ref: string) => string | null;
  onImageLoad: () => void;
}

export class Renderer {
  constructor(canvas: HTMLCanvasElement, options: RendererOptions);
  canvas: HTMLCanvasElement;
  slides: WrappedSlide[];
  seconds: number;
  readonly duration: number;
  setSlides(slides: WrappedSlide[], theme: WrappedTheme, seconds: number, transitionSpeed?: number, seed?: number): void;
  refresh(): void;
  transitionName(index: number): string;
  slideAt(t: number): { index: number; local: number };
  // endOf is the time inside slide index at its last moment, when everything has moved in.
  endOf(index: number): number;
  preload(): Promise<void>;
  drawFrame(t: number): void;
}
