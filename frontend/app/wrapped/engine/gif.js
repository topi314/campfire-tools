// Creates animated GIFs. They have no sound and only 256 colors, so they are small in size and frames per second.

import {H, makeCanvas, W} from "./draw.js";
import {breathe} from "./mp4.js";

const WIDTH = 360;
const HEIGHT = (WIDTH * H) / W;
const FPS = 10;
// How different a pixel may be before it is drawn again. Unchanged ones take almost no space.
const TOLERANCE = 13;
// Pixels that stay as they are.
const SAME = 255;

// A fixed pattern hides the steps between the few colors, and doesn't flicker like noise.
const PATTERN = [0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5].map((v) => (v - 7.5) * 0.9);

class Writer {
    constructor() {
        this.parts = [];
        this.bytes = [];
    }

    put(...bytes) {
        this.bytes.push(...bytes);
    }

    short(v) {
        this.bytes.push(v & 255, v >> 8);
    }

    add(array) {
        this.parts.push(Uint8Array.from(this.bytes), array);
        this.bytes = [];
    }

    finish() {
        this.parts.push(Uint8Array.from(this.bytes));
        return new Blob(this.parts, {type: "image/gif"});
    }
}

// makePalette picks up to 255 colors for some pictures: the space of all colors is cut in half again and again where
// most pixels are.
function makePalette(pictures) {
    const counts = new Map();
    for (const data of pictures) {
        for (let i = 0; i < data.length; i += 4) {
            const key = ((data[i] >> 3) << 10) | ((data[i + 1] >> 3) << 5) | (data[i + 2] >> 3);
            let c = counts.get(key);
            if (!c) {
                counts.set(key, c = [0, 0, 0, 0]);
            }
            c[0] += data[i];
            c[1] += data[i + 1];
            c[2] += data[i + 2];
            c[3]++;
        }
    }
    const colors = [...counts.values()].map(([r, g, b, n]) => ({c: [r / n, g / n, b / n], n}));
    const measure = (list) => {
        const low = [255, 255, 255];
        const high = [0, 0, 0];
        let n = 0;
        for (const {c, n: count} of list) {
            n += count;
            for (let k = 0; k < 3; k++) {
                low[k] = Math.min(low[k], c[k]);
                high[k] = Math.max(high[k], c[k]);
            }
        }
        // Eyes are most sensitive to green.
        const spread = [0, 1, 2].map((k) => (high[k] - low[k]) * [1, 1.2, 0.8][k]);
        const axis = spread.indexOf(Math.max(...spread));
        return {list, axis, weight: list.length > 1 ? spread[axis] * Math.sqrt(n) : 0};
    };
    const boxes = [measure(colors)];
    while (boxes.length < SAME) {
        const at = boxes.reduce((best, b, i) => (b.weight > boxes[best].weight ? i : best), 0);
        const {list, axis, weight} = boxes[at];
        if (!weight) {
            break;
        }
        list.sort((a, b) => a.c[axis] - b.c[axis]);
        const half = list.reduce((sum, v) => sum + v.n, 0) / 2;
        let cut = 0;
        for (let sum = 0; cut < list.length - 1 && sum + list[cut].n <= half; cut++) {
            sum += list[cut].n;
        }
        cut = Math.max(cut, 1);
        boxes.splice(at, 1, measure(list.slice(0, cut)), measure(list.slice(cut)));
    }
    const palette = new Uint8Array(256 * 3);
    boxes.forEach(({list}, i) => {
        const n = list.reduce((sum, v) => sum + v.n, 0);
        for (let k = 0; k < 3; k++) {
            palette[i * 3 + k] = Math.round(list.reduce((sum, v) => sum + v.c[k] * v.n, 0) / n);
        }
    });
    return {colors: palette, count: boxes.length, cache: new Int16Array(32768).fill(-1)};
}

function nearest({colors, count, cache}, r, g, b) {
    const key = ((r >> 3) << 10) | ((g >> 3) << 5) | (b >> 3);
    if (cache[key] >= 0) {
        return cache[key];
    }
    let best = 0;
    let least = Infinity;
    for (let i = 0; i < count; i++) {
        const d = (colors[i * 3] - r) ** 2 + 1.4 * (colors[i * 3 + 1] - g) ** 2 + 0.7 * (colors[i * 3 + 2] - b) ** 2;
        if (d < least) {
            least = d;
            best = i;
        }
    }
    cache[key] = best;
    return best;
}

// compress packs the numbers of a frame with LZW, in blocks like GIF wants them.
function compress(pixels) {
    const CLEAR = 256;
    const out = new Uint8Array(pixels.length * 2 + 1024);
    let at = 1;
    let blockStart = 0;
    let buffer = 0;
    let filled = 0;
    const table = new Int16Array(4096 * 256).fill(-1);
    let used = [];
    let next = CLEAR + 2;
    let size = 9;

    const byte = (v) => {
        if (at - blockStart === 256) {
            out[blockStart] = 255;
            blockStart = at++;
        }
        out[at++] = v;
    };
    const emit = (code) => {
        buffer |= code << filled;
        filled += size;
        while (filled >= 8) {
            byte(buffer & 255);
            buffer >>>= 8;
            filled -= 8;
        }
    };

    emit(CLEAR);
    let current = pixels[0];
    for (let i = 1; i < pixels.length; i++) {
        const key = current * 256 + pixels[i];
        if (table[key] >= 0) {
            current = table[key];
            continue;
        }
        emit(current);
        if (next < 4096) {
            table[key] = next;
            used.push(key);
            if (next === 1 << size && size < 12) {
                size++;
            }
            next++;
        } else {
            emit(CLEAR);
            used.forEach((k) => {
                table[k] = -1;
            });
            used = [];
            next = CLEAR + 2;
            size = 9;
        }
        current = pixels[i];
    }
    emit(current);
    emit(CLEAR + 1);
    if (filled > 0) {
        byte(buffer & 255);
    }
    out[blockStart] = at - blockStart - 1;
    if (out[blockStart]) {
        out[at++] = 0;
    }
    return out.slice(0, at);
}

// encodeGIF draws all slides into a GIF.
export async function encodeGIF(renderer, {onProgress, onFinishing, signal}) {
    const small = makeCanvas(WIDTH, HEIGHT);
    const ctx = small.getContext("2d", {willReadFrequently: true});
    ctx.imageSmoothingQuality = "high";
    const picture = (t) => {
        renderer.drawFrame(t);
        ctx.drawImage(renderer.canvas, 0, 0, WIDTH, HEIGHT);
        return ctx.getImageData(0, 0, WIDTH, HEIGHT).data;
    };

    const out = new Writer();
    out.put(...[..."GIF89a"].map((c) => c.charCodeAt(0)));
    out.short(WIDTH);
    out.short(HEIGHT);
    out.put(0x70, 0, 0);
    // Repeat forever.
    out.put(0x21, 0xff, 11, ...[..."NETSCAPE2.0"].map((c) => c.charCodeAt(0)), 3, 1, 0, 0, 0);

    const frames = Math.max(Math.round(renderer.duration * FPS), 1);
    const shown = new Int16Array(WIDTH * HEIGHT * 3).fill(-1000);
    const pixels = new Uint8Array(WIDTH * HEIGHT);
    let palette = null;
    let slide = -1;
    for (let f = 0; f < frames; f++) {
        if (signal?.aborted) {
            return null;
        }
        const {index} = renderer.slideAt(f / FPS);
        if (index !== slide) {
            slide = index;
            // Every slide has its own colors, with those of its transition.
            palette = makePalette([0, 0.12, 0.25, 0.5, 0.98].map((p) => picture((index + p) * renderer.seconds).slice()));
        }
        const data = picture(f / FPS);
        for (let i = 0, p = 0; p < pixels.length; i += 4, p++) {
            const at = p * 3;
            const [r, g, b] = [data[i], data[i + 1], data[i + 2]];
            if (Math.abs(shown[at] - r) < TOLERANCE && Math.abs(shown[at + 1] - g) < TOLERANCE && Math.abs(shown[at + 2] - b) < TOLERANCE) {
                pixels[p] = SAME;
                continue;
            }
            const shift = PATTERN[((Math.floor(p / WIDTH) & 3) << 2) | (p % WIDTH & 3)];
            const clamp = (v) => Math.max(0, Math.min(255, Math.round(v + shift)));
            const color = nearest(palette, clamp(r), clamp(g), clamp(b));
            pixels[p] = color;
            shown[at] = palette.colors[color * 3];
            shown[at + 1] = palette.colors[color * 3 + 1];
            shown[at + 2] = palette.colors[color * 3 + 2];
        }
        // Keep the last frame below, with one color standing for what stays the same.
        out.put(0x21, 0xf9, 4, (1 << 2) | 1);
        out.short(100 / FPS);
        out.put(SAME, 0);
        out.put(0x2c);
        out.short(0);
        out.short(0);
        out.short(WIDTH);
        out.short(HEIGHT);
        out.put(0x80 | 7);
        out.add(palette.colors);
        out.put(8);
        out.add(compress(pixels));
        onProgress?.(f / frames);
        await breathe();
    }
    onFinishing?.();
    onProgress?.(1);
    out.put(0x3b);
    return out.finish();
}
