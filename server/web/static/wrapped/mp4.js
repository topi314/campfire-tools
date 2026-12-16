// Creates MP4 files with H.264 video and AAC sound. Unlike the browser's recorder this doesn't run in real time:
// every frame is drawn and encoded as fast as the computer can.

import {audioConfig, encodeAAC, FRAME} from "./aac.js";

const FPS = 30;
const RATE = 48000;
const VIDEO_BITRATE = 10_000_000;
const AUDIO_BITRATE = 192_000;
// A new key frame every two seconds keeps jumping around in the video fast.
const KEY_FRAMES = 2 * FPS;
// Frames that may wait for the encoder.
const MAX_QUEUE = 6;

// High profile first, it looks best. Baseline is for encoders that can't do more.
const CODECS = ["avc1.640028", "avc1.4d0028", "avc1.42e028"];

const videoConfig = (codec, {width, height}) => ({
    codec, width, height, bitrate: VIDEO_BITRATE, framerate: FPS, avc: {format: "avc"}, latencyMode: "quality",
});

// findCodec returns the configuration of an H.264 encoder, null when the browser has none.
async function findCodec(canvas) {
    if (typeof VideoEncoder === "undefined" || typeof VideoFrame === "undefined") {
        return null;
    }
    for (const codec of CODECS) {
        const config = videoConfig(codec, canvas);
        try {
            if ((await VideoEncoder.isConfigSupported(config)).supported) {
                return config;
            }
        } catch {
            // Not even known to this browser.
        }
    }
    return null;
}

export async function supportsMP4(canvas) {
    return !!(await findCodec(canvas));
}

// breathe lets the page react in between. Unlike timers it isn't slowed down in background tabs.
export function breathe() {
    return new Promise((resolve) => {
        const {port1, port2} = new MessageChannel();
        port1.onmessage = () => {
            port1.close();
            resolve();
        };
        port2.postMessage(0);
    });
}

// encodeMP4 draws and encodes all frames. sound is an AudioBuffer with 48 kHz or null.
export async function encodeMP4(renderer, sound, {onProgress, onFinishing, signal}) {
    const {canvas, duration} = renderer;
    const config = await findCodec(canvas);
    if (!config) {
        throw new Error("This browser can't create MP4 files");
    }
    const video = {samples: [], config: null, color: null};
    let failed = null;
    const encoder = new VideoEncoder({
        output(chunk, info) {
            if (info?.decoderConfig?.description) {
                const d = info.decoderConfig.description;
                video.config ||= new Uint8Array(ArrayBuffer.isView(d) ? d.buffer.slice(d.byteOffset, d.byteOffset + d.byteLength) : d.slice(0));
                video.color ||= info.decoderConfig.colorSpace;
            }
            const bytes = new Uint8Array(chunk.byteLength);
            chunk.copyTo(bytes);
            video.samples.push({bytes, key: chunk.type === "key", frame: Math.round((chunk.timestamp * FPS) / 1e6)});
        },
        error(e) {
            failed = e;
        },
    });

    try {
        encoder.configure(config);
        const frames = Math.max(Math.round(duration * FPS), 1);
        for (let i = 0; i < frames; i++) {
            if (signal?.aborted) {
                return null;
            }
            if (failed) {
                throw failed;
            }
            renderer.drawFrame(i / FPS);
            const frame = new VideoFrame(canvas, {timestamp: Math.round((i * 1e6) / FPS), duration: Math.round(1e6 / FPS)});
            encoder.encode(frame, {keyFrame: i % KEY_FRAMES === 0});
            frame.close();
            while (encoder.encodeQueueSize > MAX_QUEUE && !failed && !signal?.aborted) {
                await breathe();
            }
            if (i % 3 === 0) {
                onProgress?.((i / frames) * (sound ? 0.9 : 0.98));
                await breathe();
            }
        }
        await encoder.flush();
        if (failed) {
            throw failed;
        }
    } finally {
        if (encoder.state !== "closed") {
            encoder.close();
        }
    }
    if (!video.config || !video.samples.length) {
        throw new Error("The browser's video encoder returned nothing");
    }

    let audio = null;
    if (sound) {
        audio = await encodeSound(sound, (p) => onProgress?.(0.9 + p * 0.09), signal);
        if (signal?.aborted) {
            return null;
        }
    }
    onFinishing?.();
    onProgress?.(1);
    return new Blob(muxMP4({...video, width: canvas.width, height: canvas.height}, audio), {type: "video/mp4"});
}

// encodeSound uses the browser's AAC encoder, or the one in aac.js where there is none.
async function encodeSound(sound, onProgress, signal) {
    const config = {codec: "mp4a.40.2", sampleRate: RATE, numberOfChannels: 2, bitrate: AUDIO_BITRATE};
    let supported = false;
    try {
        supported = typeof AudioEncoder !== "undefined" && (await AudioEncoder.isConfigSupported(config)).supported;
    } catch {
        // Then it isn't.
    }
    if (supported) {
        try {
            return await encodeWithBrowser(sound, config, onProgress);
        } catch (e) {
            console.info("The browser's AAC encoder failed, using our own", e);
        }
    }
    const aborted = {};
    try {
        const frames = await encodeAAC(sound, {
            bitrate: AUDIO_BITRATE,
            onProgress,
            pause: async () => {
                if (signal?.aborted) {
                    throw aborted;
                }
                await breathe();
            },
        });
        return {frames, config: audioConfig, length: sound.length, priming: FRAME};
    } catch (e) {
        if (e === aborted) {
            return null;
        }
        throw e;
    }
}

// bare removes the header some encoders put in front of every AAC frame. MP4 files have it in one place for all of them.
function bare(bytes) {
    const header = bytes.length > 9 && bytes[0] === 0xff && (bytes[1] & 0xf6) === 0xf0;
    return header ? bytes.subarray(bytes[1] & 1 ? 7 : 9) : bytes;
}

async function encodeWithBrowser(sound, config, onProgress) {
    const frames = [];
    let failed = null;
    const encoder = new AudioEncoder({
        output(chunk, info) {
            const made = info?.decoderConfig;
            if (made && (made.sampleRate !== RATE || made.numberOfChannels !== 2)) {
                failed = new Error("The browser's AAC encoder changed the format");
            }
            const bytes = new Uint8Array(chunk.byteLength);
            chunk.copyTo(bytes);
            frames.push(bare(bytes));
        },
        error(e) {
            failed = e;
        },
    });
    try {
        encoder.configure(config);
        const left = sound.getChannelData(0);
        const right = sound.numberOfChannels > 1 ? sound.getChannelData(1) : left;
        const step = RATE / 2;
        for (let at = 0; at < sound.length && !failed; at += step) {
            const n = Math.min(step, sound.length - at);
            const data = new Float32Array(n * 2);
            data.set(left.subarray(at, at + n), 0);
            data.set(right.subarray(at, at + n), n);
            const part = new AudioData({format: "f32-planar", sampleRate: RATE, numberOfFrames: n, numberOfChannels: 2, timestamp: Math.round((at * 1e6) / RATE), data});
            encoder.encode(part);
            part.close();
            onProgress(at / sound.length);
            await breathe();
        }
        await encoder.flush();
    } finally {
        if (encoder.state !== "closed") {
            encoder.close();
        }
    }
    if (failed || !frames.length) {
        throw failed || new Error("no sound");
    }
    // Encoders start with some silence. They don't say how much, but it is what is left over in the frames.
    const extra = frames.length * FRAME - sound.length;
    // The browser also describes the stream, but Safari's description is wrong and makes the file silent
    // (https://bugs.webkit.org/show_bug.cgi?id=302253). It is always the same for this format, so ours is used.
    return {frames, config: audioConfig, length: sound.length, priming: extra >= 2048 ? 2048 : extra >= FRAME ? FRAME : 0};
}

// The container

const text = (s) => Uint8Array.from(s, (c) => c.charCodeAt(0));
const u8 = (...v) => Uint8Array.from(v);
const u16 = (...v) => Uint8Array.from(v.flatMap((n) => [(n >> 8) & 255, n & 255]));
const u32 = (...v) => Uint8Array.from(v.flatMap((n) => [(n >>> 24) & 255, (n >>> 16) & 255, (n >>> 8) & 255, n & 255]));

// list packs many numbers with 32 bits.
function list(numbers) {
    const out = new DataView(new ArrayBuffer(numbers.length * 4));
    numbers.forEach((n, i) => out.setUint32(i * 4, n));
    return new Uint8Array(out.buffer);
}

function box(type, ...parts) {
    const size = parts.reduce((sum, p) => sum + p.length, 8);
    const out = new Uint8Array(size);
    out.set(u32(size));
    out.set(text(type), 4);
    let at = 8;
    for (const p of parts) {
        out.set(p, at);
        at += p.length;
    }
    return out;
}

const full = (type, version, flags, ...parts) => box(type, u32(((version << 24) | flags) >>> 0), ...parts);
const MATRIX = u32(0x10000, 0, 0, 0, 0x10000, 0, 0, 0, 0x40000000);
const MOVIE_SCALE = 1000;

// runs shortens equal numbers in a row to [count, value].
function runs(values) {
    const out = [];
    for (const v of values) {
        if (out.length && out[out.length - 1][1] === v) {
            out[out.length - 1][0]++;
        } else {
            out.push([1, v]);
        }
    }
    return out;
}

// muxMP4 returns the parts of the file. The index comes first, so players can start before everything is loaded.
export function muxMP4(video, audio) {
    const scale = FPS * 512;
    const tracks = [];

    // Encoders may reorder frames. Then the file needs to know when each one is shown.
    const offsets = video.samples.map((s, i) => s.frame - i);
    const early = Math.max(0, ...offsets.map((o) => -o));
    tracks.push({
        id: 1,
        kind: "video",
        scale,
        samples: video.samples.map((s) => ({bytes: s.bytes, duration: 512, key: s.key})),
        offsets: offsets.some((o) => o !== 0) ? offsets.map((o) => (o + early) * 512) : null,
        start: early * 512,
        seconds: video.samples.length / FPS,
        entry: videoEntry(video),
        size: [video.width, video.height],
    });
    if (audio) {
        tracks.push({
            id: 2,
            kind: "audio",
            scale: RATE,
            samples: audio.frames.map((bytes) => ({bytes, duration: FRAME, key: true})),
            offsets: null,
            start: audio.priming,
            seconds: audio.length / RATE,
            entry: audioEntry(audio),
        });
    }

    // Chunks of half a second alternate, so players don't have to jump between sound and picture.
    const chunks = [];
    for (let part = 0, left = true; left; part++) {
        left = false;
        for (const track of tracks) {
            const per = Math.ceil((track.scale / track.samples[0].duration) / 2);
            const samples = track.samples.slice(part * per, (part + 1) * per);
            if (samples.length) {
                chunks.push({track, samples});
                left = true;
            }
        }
    }

    const head = box("ftyp", text("isom"), u32(0x200), text("isomiso2avc1mp41"));
    const build = (first) => {
        let at = first;
        for (const track of tracks) {
            track.chunks = [];
        }
        for (const chunk of chunks) {
            chunk.track.chunks.push({at, count: chunk.samples.length});
            at += chunk.samples.reduce((sum, s) => sum + s.bytes.length, 0);
        }
        const length = Math.round(Math.max(...tracks.map((t) => t.seconds)) * MOVIE_SCALE);
        return box("moov",
            full("mvhd", 0, 0, u32(0, 0, MOVIE_SCALE, length, 0x10000), u16(0x100, 0), u32(0, 0), MATRIX, u32(0, 0, 0, 0, 0, 0, tracks.length + 1)),
            ...tracks.map(trackBox));
    };
    // The index has the same size wherever the data starts.
    const size = build(0).length;
    const start = head.length + size + 8;
    const index = build(start);
    const data = chunks.flatMap((c) => c.samples.map((s) => s.bytes));
    const total = data.reduce((sum, d) => sum + d.length, 8);
    return [head, index, u32(total), text("mdat"), ...data];
}

function trackBox(track) {
    const {samples, scale, seconds} = track;
    const video = track.kind === "video";
    const length = Math.round(seconds * MOVIE_SCALE);
    const media = samples.reduce((sum, s) => sum + s.duration, 0);
    const keys = samples.flatMap((s, i) => (s.key ? [i + 1] : []));
    const perChunk = runs(track.chunks.map((c) => c.count));
    let chunk = 1;
    const chunkRuns = perChunk.map(([count, n]) => {
        const entry = [chunk, n, 1];
        chunk += count;
        return entry;
    });
    const [w, h] = track.size || [0, 0];

    return box("trak",
        full("tkhd", 0, 3, u32(0, 0, track.id, 0, length, 0, 0), u16(0, 0, video ? 0 : 0x100, 0), MATRIX, u32(w * 0x10000, h * 0x10000)),
        // Skips what comes before the real start, like the silence at the start of the sound.
        box("edts", full("elst", 0, 0, u32(1, length, track.start, 0x10000))),
        box("mdia",
            full("mdhd", 0, 0, u32(0, 0, scale, media), u16(0x55c4, 0)),
            full("hdlr", 0, 0, u32(0), text(video ? "vide" : "soun"), u32(0, 0, 0), text(video ? "Video\0" : "Sound\0")),
            box("minf",
                video ? full("vmhd", 0, 1, u16(0, 0, 0, 0)) : full("smhd", 0, 0, u16(0, 0)),
                box("dinf", full("dref", 0, 0, u32(1), full("url ", 0, 1))),
                box("stbl",
                    full("stsd", 0, 0, u32(1), track.entry),
                    full("stts", 0, 0, u32(1, samples.length, samples[0].duration)),
                    ...(track.offsets ? [full("ctts", 0, 0, u32(runs(track.offsets).length), list(runs(track.offsets).flat()))] : []),
                    ...(keys.length < samples.length ? [full("stss", 0, 0, u32(keys.length), list(keys))] : []),
                    full("stsc", 0, 0, u32(chunkRuns.length), list(chunkRuns.flat())),
                    full("stsz", 0, 0, u32(0, samples.length), list(samples.map((s) => s.bytes.length))),
                    full("stco", 0, 0, u32(track.chunks.length), list(track.chunks.map((c) => c.at))),
                ),
            ),
        ),
    );
}

// Numbers for the colors, from the standard.
const PRIMARIES = {bt709: 1, bt470bg: 5, smpte170m: 6};
const TRANSFER = {bt709: 1, smpte170m: 6, "iec61966-2-1": 13};
const COLOR_MATRIX = {rgb: 0, bt709: 1, bt470bg: 5, smpte170m: 6};

function videoEntry({config, color, width, height}) {
    const parts = [box("avcC", config)];
    if (color?.matrix && color.matrix in COLOR_MATRIX) {
        parts.push(box("colr", text("nclx"),
            u16(PRIMARIES[color.primaries] ?? 2, TRANSFER[color.transfer] ?? 2, COLOR_MATRIX[color.matrix]), u8(color.fullRange ? 0x80 : 0)));
    }
    return box("avc1", u32(0), u16(0, 1), u32(0, 0, 0, 0), u16(width, height), u32(0x480000, 0x480000, 0), u16(1), new Uint8Array(32), u16(0x18, 0xffff), ...parts);
}

function audioEntry({config}) {
    const tag = (id, ...parts) => {
        const body = parts.flatMap((p) => [...p]);
        return u8(id, body.length, ...body);
    };
    const stream = tag(3, u16(0), u8(0),
        tag(4, u8(0x40, 0x15, 0, 0, 0), u32(AUDIO_BITRATE, AUDIO_BITRATE), tag(5, config)),
        tag(6, u8(2)));
    return box("mp4a", u32(0), u16(0, 1), u32(0, 0), u16(2, 16, 0, 0), u32(RATE * 0x10000), full("esds", 0, 0, stream));
}
