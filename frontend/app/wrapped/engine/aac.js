// A small AAC-LC encoder for browsers that can't encode AAC themselves, like Firefox. MP4 files need AAC to play
// everywhere. It only uses long blocks and aims for a constant quality, which is plenty for background music.

import {BOOKS, SCALE_CODES} from "./aactables.js";

export const FRAME = 1024;
const RATE = 48000;
const RATE_INDEX = 3;

// Where the scale factor bands start at 48 kHz.
const BANDS = [
    0, 4, 8, 12, 16, 20, 24, 28, 32, 36, 40, 48, 56, 64, 72, 80, 88, 96, 108, 120, 132, 144, 160, 176, 196, 216, 240, 264, 292,
    320, 352, 384, 416, 448, 480, 512, 544, 576, 608, 640, 672, 704, 736, 768, 800, 832, 864, 896, 928, 1024,
];
// Up to 18 kHz, hardly anybody hears more.
const MAX_BAND = 43;

// Values per code, largest value, and whether the sign is part of the code, for every code book.
const BOOK_INFO = [
    null, [4, 1, true], [4, 1, true], [4, 2, false], [4, 2, false], [2, 4, true], [2, 4, true],
    [2, 7, false], [2, 7, false], [2, 12, false], [2, 12, false], [2, 16, false],
];
const ESCAPE = 11;
const MAX_VALUE = 8191;

// audioConfig describes the stream for the MP4 file: AAC-LC, 48 kHz, stereo.
export const audioConfig = new Uint8Array([(2 << 3) | (RATE_INDEX >> 1), ((RATE_INDEX & 1) << 7) | (2 << 3)]);

class Bits {
    constructor() {
        this.bytes = [];
        this.value = 0;
        this.count = 0;
    }

    put(value, bits) {
        for (let left = bits; left > 0;) {
            const take = Math.min(8 - this.count, left);
            this.value = (this.value << take) | ((value >>> (left - take)) & ((1 << take) - 1));
            this.count += take;
            left -= take;
            if (this.count === 8) {
                this.bytes.push(this.value);
                this.value = 0;
                this.count = 0;
            }
        }
    }

    finish() {
        if (this.count) {
            this.put(0, 8 - this.count);
        }
        return Uint8Array.from(this.bytes);
    }
}

// makeMDCT returns the transform of 2048 samples into 1024 frequencies, calculated with an FFT of 512 points.
function makeMDCT() {
    const N = FRAME * 2;
    const n4 = N / 4;
    const window = Float64Array.from({length: N}, (_, i) => Math.sin((Math.PI / N) * (i + 0.5)));
    const cos = Float64Array.from({length: n4}, (_, i) => Math.cos((2 * Math.PI * (i + 1 / 8)) / N));
    const sin = Float64Array.from({length: n4}, (_, i) => Math.sin((2 * Math.PI * (i + 1 / 8)) / N));
    const re = new Float64Array(n4);
    const im = new Float64Array(n4);
    const turned = new Float64Array(FRAME);
    const fftCos = Float64Array.from({length: n4 / 2}, (_, i) => Math.cos((2 * Math.PI * i) / n4));
    const fftSin = Float64Array.from({length: n4 / 2}, (_, i) => -Math.sin((2 * Math.PI * i) / n4));

    const fft = () => {
        for (let i = 1, j = 0; i < n4; i++) {
            let bit = n4 >> 1;
            for (; j & bit; bit >>= 1) {
                j ^= bit;
            }
            j ^= bit;
            if (i < j) {
                [re[i], re[j]] = [re[j], re[i]];
                [im[i], im[j]] = [im[j], im[i]];
            }
        }
        for (let size = 2; size <= n4; size <<= 1) {
            const half = size >> 1;
            const step = n4 / size;
            for (let start = 0; start < n4; start += size) {
                for (let k = 0; k < half; k++) {
                    const a = start + k;
                    const b = a + half;
                    const c = fftCos[k * step];
                    const s = fftSin[k * step];
                    const xr = re[b] * c - im[b] * s;
                    const xi = re[b] * s + im[b] * c;
                    re[b] = re[a] - xr;
                    im[b] = im[a] - xi;
                    re[a] += xr;
                    im[a] += xi;
                }
            }
        }
    };

    return (samples, at, out) => {
        const x = (i) => (samples[at + i] || 0) * window[i];
        const h = FRAME;
        const q = h / 2;
        // Fold the overlapping halves into 1024 values.
        for (let i = 0; i < q; i++) {
            turned[i] = -x(3 * q - 1 - i) - x(3 * q + i);
            turned[q + i] = x(i) - x(h - 1 - i);
        }
        for (let i = 0; i < n4; i++) {
            const a = turned[2 * i];
            const b = turned[h - 1 - 2 * i];
            re[i] = a * cos[i] + b * sin[i];
            im[i] = b * cos[i] - a * sin[i];
        }
        fft();
        for (let i = 0; i < n4; i++) {
            const a = re[i] * cos[i] + im[i] * sin[i];
            const b = im[i] * cos[i] - re[i] * sin[i];
            out[2 * i] = 2 * a;
            out[h - 1 - 2 * i] = -2 * b;
        }
    };
}

// bandBits returns how many bits a band needs with a code book.
function bandBits(values, from, to, book) {
    const [size, , signed] = BOOK_INFO[book];
    const {bits} = BOOKS[book];
    let sum = 0;
    for (let i = from; i < to; i += size) {
        sum += bits[codeIndex(values, i, book)];
        if (!signed) {
            for (let k = 0; k < size; k++) {
                const v = Math.abs(values[i + k]);
                sum += v ? 1 : 0;
                if (book === ESCAPE && v > 15) {
                    sum += 2 * Math.floor(Math.log2(v)) - 3;
                }
            }
        }
    }
    return sum;
}

function codeIndex(v, i, book) {
    const a = Math.abs;
    switch (book) {
        case 1:
        case 2:
            return 27 * (v[i] + 1) + 9 * (v[i + 1] + 1) + 3 * (v[i + 2] + 1) + v[i + 3] + 1;
        case 3:
        case 4:
            return 27 * a(v[i]) + 9 * a(v[i + 1]) + 3 * a(v[i + 2]) + a(v[i + 3]);
        case 5:
        case 6:
            return 9 * (v[i] + 4) + v[i + 1] + 4;
        case 7:
        case 8:
            return 8 * a(v[i]) + a(v[i + 1]);
        case 9:
        case 10:
            return 13 * a(v[i]) + a(v[i + 1]);
        default:
            return 17 * Math.min(a(v[i]), 16) + Math.min(a(v[i + 1]), 16);
    }
}

function writeBand(out, values, from, to, book) {
    const [size, , signed] = BOOK_INFO[book];
    const {bits, codes} = BOOKS[book];
    for (let i = from; i < to; i += size) {
        const index = codeIndex(values, i, book);
        out.put(codes[index], bits[index]);
        if (signed) {
            continue;
        }
        for (let k = 0; k < size; k++) {
            if (values[i + k]) {
                out.put(values[i + k] < 0 ? 1 : 0, 1);
            }
        }
        for (let k = 0; k < size && book === ESCAPE; k++) {
            const v = Math.abs(values[i + k]);
            if (v > 15) {
                const length = Math.floor(Math.log2(v));
                // As many ones as there are more than 4 bits, a zero, and the value without its first bit.
                out.put((1 << (length - 3)) - 2, length - 3);
                out.put(v - (1 << length), length);
            }
        }
    }
}

// Channel turns the spectrum of one channel into codes.
class Channel {
    constructor() {
        this.spectrum = new Float64Array(FRAME);
        this.power = new Float64Array(FRAME);
        this.values = new Int32Array(FRAME);
        this.wanted = new Float64Array(MAX_BAND);
        this.scales = new Int32Array(MAX_BAND);
        this.books = new Uint8Array(MAX_BAND);
    }

    // prepare decides how exact every band has to be. Loud bands hide more noise than quiet ones.
    prepare() {
        for (let i = 0; i < FRAME; i++) {
            this.power[i] = Math.abs(this.spectrum[i]) ** 0.75;
        }
        for (let b = 0; b < MAX_BAND; b++) {
            let energy = 0;
            for (let i = BANDS[b]; i < BANDS[b + 1]; i++) {
                energy += this.spectrum[i] ** 2;
            }
            const loud = Math.log2(Math.sqrt(energy / (BANDS[b + 1] - BANDS[b])) + 1e-9);
            // High tones may be coded a bit less exact.
            this.wanted[b] = 0.55 * loud + 0.03 * b;
        }
    }

    // quantize calculates the values with a coarseness, and returns how many bits they need.
    quantize(coarse) {
        let total = 0;
        let last = -1;
        for (let b = 0; b < MAX_BAND; b++) {
            let scale = Math.max(1, Math.round(100 + 4 * (this.wanted[b] + coarse)));
            let most = 0;
            for (;;) {
                const factor = 2 ** (-0.1875 * (scale - 100));
                most = 0;
                for (let i = BANDS[b]; i < BANDS[b + 1]; i++) {
                    const v = Math.floor(this.power[i] * factor + 0.4054);
                    most = Math.max(most, v);
                    this.values[i] = this.spectrum[i] < 0 ? -v : v;
                }
                if (most <= MAX_VALUE) {
                    break;
                }
                scale += 4;
            }
            this.scales[b] = scale;
            if (!most) {
                this.books[b] = 0;
                continue;
            }
            let best = 0;
            let bits = Infinity;
            for (let book = 1; book <= ESCAPE; book++) {
                if (BOOK_INFO[book][1] < most && book !== ESCAPE) {
                    continue;
                }
                // A change of the book costs about nine bits.
                const needed = bandBits(this.values, BANDS[b], BANDS[b + 1], book) + (book === this.books[b - 1] ? 0 : 9);
                if (needed < bits) {
                    best = book;
                    bits = needed;
                }
            }
            this.books[b] = best;
            total += bits;
            if (last >= 0) {
                // Neighbors can only differ by 60.
                this.scales[b] = Math.max(this.scales[last] - 60, Math.min(this.scales[last] + 60, scale));
                total += SCALE_CODES.bits[this.scales[b] - this.scales[last] + 60];
                if (this.scales[b] !== scale) {
                    this.redo(b);
                }
            }
            last = b;
        }
        return total;
    }

    // redo calculates a band again after its scale factor was limited.
    redo(b) {
        const factor = 2 ** (-0.1875 * (this.scales[b] - 100));
        for (let i = BANDS[b]; i < BANDS[b + 1]; i++) {
            const v = Math.min(Math.floor(this.power[i] * factor + 0.4054), MAX_VALUE);
            this.values[i] = this.spectrum[i] < 0 ? -v : v;
        }
        this.books[b] = ESCAPE;
    }

    write(out) {
        const first = this.books.findIndex((book) => book > 0);
        let last = first < 0 ? 100 : this.scales[first];
        out.put(Math.max(0, Math.min(255, last)), 8);
        for (let b = 0; b < MAX_BAND;) {
            let end = b + 1;
            while (end < MAX_BAND && this.books[end] === this.books[b]) {
                end++;
            }
            out.put(this.books[b], 4);
            let length = end - b;
            for (; length >= 31; length -= 31) {
                out.put(31, 5);
            }
            out.put(length, 5);
            b = end;
        }
        for (let b = 0; b < MAX_BAND; b++) {
            if (this.books[b]) {
                const index = this.scales[b] - last + 60;
                out.put(SCALE_CODES.codes[index], SCALE_CODES.bits[index]);
                last = this.scales[b];
            }
        }
        // No pulses, no noise shaping, no gain control.
        out.put(0, 3);
        for (let b = 0; b < MAX_BAND; b++) {
            if (this.books[b]) {
                writeBand(out, this.values, BANDS[b], BANDS[b + 1], this.books[b]);
            }
        }
    }
}

// encodeAAC turns an AudioBuffer with 48 kHz into AAC frames of 1024 samples. The first frame only contains the
// fade-in of the transform, players skip it with the edit list of the file.
export async function encodeAAC(buffer, {bitrate = 192_000, onProgress, pause} = {}) {
    if (buffer.sampleRate !== RATE) {
        throw new Error("The sound has the wrong sample rate");
    }
    const left = buffer.getChannelData(0);
    const right = buffer.numberOfChannels > 1 ? buffer.getChannelData(1) : left;
    const mdct = makeMDCT();
    const spectrum = [new Float64Array(FRAME), new Float64Array(FRAME)];
    const channels = [new Channel(), new Channel()];
    const count = Math.ceil(buffer.length / FRAME) + 1;
    const budget = (bitrate * FRAME) / RATE;
    const frames = [];
    let coarse = -2;

    for (let n = 0; n < count; n++) {
        [left, right].forEach((samples, c) => mdct(samples, (n - 1) * FRAME, spectrum[c]));
        // Similar channels take less space as middle and side.
        let same = 0;
        let apart = 0;
        for (let i = 0; i < FRAME; i++) {
            same += Math.abs(spectrum[0][i] + spectrum[1][i]);
            apart += Math.abs(spectrum[0][i] - spectrum[1][i]);
        }
        const middle = apart < same * 0.6;
        for (let i = 0; i < FRAME; i++) {
            const [l, r] = [spectrum[0][i] * 32768, spectrum[1][i] * 32768];
            channels[0].spectrum[i] = middle ? (l + r) / 2 : l;
            channels[1].spectrum[i] = middle ? (l - r) / 2 : r;
        }
        channels.forEach((c) => c.prepare());

        // The finest quality that still fits, starting with the one of the last frame.
        const size = (v) => channels[0].quantize(v) + channels[1].quantize(v) + 60;
        let low = coarse - 1;
        let high = coarse + 1;
        while (size(high) > budget && high < 20) {
            low = high;
            high += 2;
        }
        while (low > -14 && size(low) <= budget) {
            high = low;
            low -= 2;
        }
        for (let i = 0; i < 4; i++) {
            const half = (low + high) / 2;
            if (size(half) > budget) {
                low = half;
            } else {
                high = half;
            }
        }
        coarse = high;
        size(coarse);

        const out = new Bits();
        // A pair of channels that share their window: long, sine shaped, all bands used, no prediction.
        out.put(1, 3);
        out.put(0, 4);
        out.put(1, 1);
        out.put(0, 4);
        out.put(MAX_BAND, 6);
        out.put(0, 1);
        out.put(middle ? 2 : 0, 2);
        channels.forEach((c) => c.write(out));
        out.put(7, 3);
        frames.push(out.finish());

        if (n % 24 === 0) {
            onProgress?.(n / count);
            await pause?.();
        }
    }
    return frames;
}
